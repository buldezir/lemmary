package appapi

import (
	"context"
	"fmt"
	"testing"

	"github.com/pocketbase/dbx"

	"lemmary/backend/internal/ai"
	"lemmary/backend/internal/models"
)

// countDB writes the columns in the shapes PocketBase does: dates as text in
// two formats, tags as a JSON array, and one legacy empty-string tags value.
// Type and correspondent are value rows, absent where a document has none.
func countDB(t *testing.T) dbx.Builder {
	t.Helper()
	db, err := dbx.Open("sqlite", "file::memory:?cache=shared&_pragma=foreign_keys(0)")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.NewQuery(`CREATE TABLE documents (
		id TEXT PRIMARY KEY, user TEXT, title TEXT, document_date TEXT, tags TEXT, ocr_text TEXT, duplicate_of TEXT DEFAULT '')`).Execute()
	if err != nil {
		t.Fatalf("create table: %v", err)
	}
	_, err = db.NewQuery(`CREATE TABLE ` + models.CustomFieldValuesCollection + ` (
		id TEXT PRIMARY KEY, document TEXT, field TEXT, option TEXT)`).Execute()
	if err != nil {
		t.Fatalf("create values table: %v", err)
	}
	_, err = db.NewQuery(`CREATE TABLE document_shares (
		id TEXT PRIMARY KEY, document TEXT, user TEXT)`).Execute()
	if err != nil {
		t.Fatalf("create shares table: %v", err)
	}
	if _, err := db.NewQuery(`CREATE TABLE library_shares (id TEXT PRIMARY KEY, owner TEXT, recipient TEXT)`).Execute(); err != nil {
		t.Fatal(err)
	}
	rows := []struct {
		id, user, date, typ, corr, tags string
	}{
		{"d1", "me", "2025-01-15", "invoice", "acme", `["tax","paid"]`},
		{"d2", "me", "2025-03-02 00:00:00.000Z", "invoice", "acme", `["paid"]`},
		{"d3", "me", "2025-11-30", "invoice", "other", `[]`},
		{"d4", "me", "2024-12-31", "letter", "acme", `["tax"]`},
		{"d5", "me", "", "letter", "", ``},
		{"d6", "you", "2025-05-05", "invoice", "acme", `["paid"]`},
	}
	for _, r := range rows {
		_, err := db.NewQuery(`INSERT INTO documents (id, user, title, document_date, tags, ocr_text)
			VALUES ({:id}, {:user}, {:title}, {:date}, {:tags}, '')`).Bind(dbx.Params{
			"id": r.id, "user": r.user, "title": "Doc " + r.id, "date": r.date, "tags": r.tags,
		}).Execute()
		if err != nil {
			t.Fatalf("insert %s: %v", r.id, err)
		}
		for field, option := range map[string]string{models.DocumentTypeFieldID: r.typ, models.CorrespondentFieldID: r.corr} {
			if option == "" {
				continue
			}
			_, err := db.NewQuery(`INSERT INTO ` + models.CustomFieldValuesCollection + ` (id, document, field, option)
				VALUES ({:id}, {:document}, {:field}, {:option})`).Bind(dbx.Params{
				"id": r.id + field, "document": r.id, "field": field, "option": option,
			}).Execute()
			if err != nil {
				t.Fatalf("insert value %s: %v", r.id, err)
			}
		}
	}
	return db
}

func groupCounts(rows []countRow) map[string]int {
	out := map[string]int{}
	for _, r := range rows {
		out[r.Key] = r.Count
	}
	return out
}

func TestCountDocumentsScopesToTheOwner(t *testing.T) {
	db := countDB(t)
	_, total, err := countDocuments(context.Background(), db, countSpec{userID: "me"})
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if total != 5 {
		t.Fatalf("total = %d, want the owner's 5 documents", total)
	}
}

func TestCountDocumentsDateRangeExcludesUndated(t *testing.T) {
	db := countDB(t)
	// An upper bound alone would admit every undated document, which sorts
	// below any date.
	_, total, err := countDocuments(context.Background(), db, countSpec{userID: "me", dateTo: "2025-12-31"})
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if total != 4 {
		t.Fatalf("total = %d, want 4 dated documents up to 2025", total)
	}
	_, in2025, err := countDocuments(context.Background(), db, countSpec{userID: "me", dateFrom: "2025-01-01", dateTo: "2025-12-31"})
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if in2025 != 3 {
		t.Fatalf("2025 = %d, want 3 (the timestamped date included)", in2025)
	}
}

func TestCountDocumentsGroupsByYearMonthTypeAndCorrespondent(t *testing.T) {
	db := countDB(t)
	ctx := context.Background()

	byYear, _, err := countDocuments(ctx, db, countSpec{userID: "me", groupBy: "year"})
	if err != nil {
		t.Fatalf("year: %v", err)
	}
	if got := groupCounts(byYear); got["2025"] != 3 || got["2024"] != 1 || got[""] != 1 {
		t.Fatalf("by year = %v", got)
	}

	byMonth, _, err := countDocuments(ctx, db, countSpec{userID: "me", groupBy: "month", dateFrom: "2025-01-01"})
	if err != nil {
		t.Fatalf("month: %v", err)
	}
	if got := groupCounts(byMonth); got["2025-01"] != 1 || got["2025-03"] != 1 || got["2025-11"] != 1 || len(got) != 3 {
		t.Fatalf("by month = %v", got)
	}

	byType, total, err := countDocuments(ctx, db, countSpec{userID: "me", groupBy: "document_type"})
	if err != nil {
		t.Fatalf("type: %v", err)
	}
	if got := groupCounts(byType); got["invoice"] != 3 || got["letter"] != 2 || total != 5 {
		t.Fatalf("by type = %v total=%d", got, total)
	}

	byCorr, _, err := countDocuments(ctx, db, countSpec{userID: "me", groupBy: "correspondent", documentTypeIDs: []string{"invoice"}})
	if err != nil {
		t.Fatalf("correspondent: %v", err)
	}
	if got := groupCounts(byCorr); got["acme"] != 2 || got["other"] != 1 {
		t.Fatalf("by correspondent = %v", got)
	}
}

func TestCountDocumentsTagsFilterAndGroupSurviveInvalidJSON(t *testing.T) {
	db := countDB(t)
	ctx := context.Background()

	_, tagged, err := countDocuments(ctx, db, countSpec{userID: "me", tagIDs: []string{"tax"}})
	if err != nil {
		t.Fatalf("tag filter: %v", err)
	}
	if tagged != 2 {
		t.Fatalf("tagged tax = %d, want 2", tagged)
	}

	byTag, total, err := countDocuments(ctx, db, countSpec{userID: "me", groupBy: "tag"})
	if err != nil {
		t.Fatalf("group by tag: %v", err)
	}
	got := groupCounts(byTag)
	// d5's tags column is the legacy empty string: it must count as untagged
	// rather than abort the query.
	if got["tax"] != 2 || got["paid"] != 2 || got[""] != 2 {
		t.Fatalf("by tag = %v", got)
	}
	if total != 5 {
		t.Fatalf("total under group-by-tag = %d, want documents not (document, tag) pairs", total)
	}
}

func TestCountDocumentsOverAnIDSetChunks(t *testing.T) {
	db := countDB(t)
	ids := []string{"d1", "d2", "d6"}
	for i := range 600 {
		ids = append(ids, fmt.Sprintf("missing%d", i))
	}
	rows, total, err := countDocuments(context.Background(), db, countSpec{userID: "me", groupBy: "correspondent", ids: ids})
	if err != nil {
		t.Fatalf("count over ids: %v", err)
	}
	if total != 2 {
		t.Fatalf("total = %d, want the two owned ids (d6 belongs to someone else)", total)
	}
	if got := groupCounts(rows); got["acme"] != 2 || len(got) != 1 {
		t.Fatalf("rows = %v", got)
	}
}

// countApp gives the retriever's stub app a database, the one thing counting
// needs beyond what search and read use.
type countApp struct {
	stubRetrieverApp
	db dbx.Builder
}

func (a countApp) DB() dbx.Builder { return a.db }

func TestCountToolResolvesFiltersAndCountsFromTheIndexWithText(t *testing.T) {
	r := hybridRetriever(t, nil)
	db := countDB(t)
	// The hybrid index holds two documents for u1; the rows above are for a
	// different owner, so a filters-only count is zero and a text count goes
	// to the index.
	r.app = countApp{stubRetrieverApp: r.app.(stubRetrieverApp), db: db}

	result, err := r.count(context.Background(), ai.CountArgs{Query: "insurance premium"})
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if result.Count != 1 {
		t.Fatalf("strict text count = %d, want the one document with both words", result.Count)
	}

	result, err = r.count(context.Background(), ai.CountArgs{Tags: []string{"nonexistent"}})
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if result.Count != 0 || len(result.Unresolved) != 1 {
		t.Fatalf("an unknown tag should count zero and be named: %+v", result)
	}
}

func TestCountToolStaysInsideTheScope(t *testing.T) {
	r := hybridRetriever(t, nil)
	r.app = countApp{stubRetrieverApp: r.app.(stubRetrieverApp), db: countDB(t)}
	r.userID = "me"
	r.scope = []string{"d1", "d2", "d6"}

	result, err := r.count(context.Background(), ai.CountArgs{})
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if result.Count != 2 {
		t.Fatalf("scoped count = %d, want the two owned ids in the scope", result.Count)
	}
}

func TestCountToolWithoutADatabaseIsRefused(t *testing.T) {
	r := hybridRetriever(t, nil)
	if _, err := r.count(context.Background(), ai.CountArgs{}); err == nil {
		t.Fatal("counting needs a database")
	}
}

func share(t *testing.T, db dbx.Builder, documentID, userID string) {
	t.Helper()
	_, err := db.NewQuery(`INSERT INTO document_shares (id, document, user)
		VALUES ({:id}, {:document}, {:user})`).Bind(dbx.Params{
		"id": documentID + "-" + userID, "document": documentID, "user": userID,
	}).Execute()
	if err != nil {
		t.Fatalf("insert share: %v", err)
	}
}

// The count sits above the list, so it has to agree with it: a document shared
// with me is one I can see.
func TestCountDocumentsIncludesSharedDocuments(t *testing.T) {
	db := countDB(t)
	share(t, db, "d6", "me")

	_, total, err := countDocuments(context.Background(), db, countSpec{userID: "me"})
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if total != 6 {
		t.Fatalf("total with one shared document = %d, want 6", total)
	}

	_, total, err = countDocuments(context.Background(), db, countSpec{userID: "you"})
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if total != 1 {
		t.Fatalf("sharing a document changed the owner's total: %d, want 1", total)
	}
}

func TestCountDocumentsIncludesLiveLibraryGrants(t *testing.T) {
	db := countDB(t)
	if _, err := db.NewQuery(`INSERT INTO library_shares (id, owner, recipient) VALUES ('grant', 'you', 'me')`).Execute(); err != nil {
		t.Fatal(err)
	}
	_, total, err := countDocuments(context.Background(), db, countSpec{userID: "me"})
	if err != nil || total != 6 {
		t.Fatalf("library count=%d err=%v", total, err)
	}
	if _, err := db.NewQuery(`DELETE FROM library_shares`).Execute(); err != nil {
		t.Fatal(err)
	}
	_, total, err = countDocuments(context.Background(), db, countSpec{userID: "me"})
	if err != nil || total != 5 {
		t.Fatalf("revoked count=%d err=%v", total, err)
	}
}
