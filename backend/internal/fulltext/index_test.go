package fulltext

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/blevesearch/bleve/v2"
	"github.com/pocketbase/pocketbase/core"

	"lemmary/backend/internal/models"
)

func testIndex(t *testing.T) *Index {
	t.Helper()
	idx := New()
	if err := idx.Open(t.TempDir()); err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = idx.Close() })
	return idx
}

func mustPut(t *testing.T, idx *Index, id string, doc map[string]any) {
	t.Helper()
	if err := idx.Put(id, doc); err != nil {
		t.Fatalf("put %s: %v", id, err)
	}
}

func searchIDs(t *testing.T, idx *Index, q Query) []string {
	t.Helper()
	res, err := idx.Search(q)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	ids := make([]string, 0, len(res.Hits))
	for _, h := range res.Hits {
		ids = append(ids, h.ID)
	}
	return ids
}

func containsID(ids []string, want string) bool {
	return slices.Contains(ids, want)
}

func TestSearchANDVsPhrase(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "both", map[string]any{
		FieldUser:    "u1",
		FieldTitle:   "Plumber invoice",
		FieldOCRText: "Paid the plumber invoice in July",
	})
	mustPut(t, idx, "split", map[string]any{
		FieldUser:    "u1",
		FieldTitle:   "Plumber visit",
		FieldOCRText: "Later an invoice arrived by mail",
	})

	andHits := searchIDs(t, idx, Query{Text: "plumber invoice", UserID: "u1"})
	if !containsID(andHits, "both") {
		t.Fatalf("AND should match combined doc, got %v", andHits)
	}
	if !containsID(andHits, "split") {
		t.Fatalf("AND should match docs that have both terms, got %v", andHits)
	}

	phraseHits := searchIDs(t, idx, Query{Text: `"plumber invoice"`, UserID: "u1"})
	if !containsID(phraseHits, "both") {
		t.Fatalf("phrase should match combined doc, got %v", phraseHits)
	}
	if containsID(phraseHits, "split") {
		t.Fatalf("phrase should not match split terms, got %v", phraseHits)
	}

	// The failure the agent tools hit constantly: one keyword guessed wrong
	// and the whole search comes back empty.
	strictThree := searchIDs(t, idx, Query{Text: "plumber invoice bathroom", UserID: "u1"})
	if len(strictThree) != 0 {
		t.Fatalf("strict AND should require every term, got %v", strictThree)
	}
	relaxedThree := searchIDs(t, idx, Query{Text: "plumber invoice bathroom", UserID: "u1", Relaxed: true})
	if !containsID(relaxedThree, "both") {
		t.Fatalf("relaxed should match 2 of 3 terms, got %v", relaxedThree)
	}

	// The first rung's floor is reported back while that rung answers.
	firstRung := mustSearch(t, idx, Query{Text: "plumber invoice bathroom", UserID: "u1", Relaxed: true})
	if firstRung.Required != 2 || firstRung.Terms != 3 {
		t.Fatalf("terms=%d required=%d, want 3 and the 2-of-3 floor", firstRung.Terms, firstRung.Required)
	}

	// The wider rung reports the lower requirement, so the caller can say the
	// hits are partial.
	oneOfThree := mustSearch(t, idx, Query{Text: "plumber skylight bathroom", UserID: "u1", Relaxed: true})
	if oneOfThree.Required != 1 || oneOfThree.Terms != 3 {
		t.Fatalf("terms=%d required=%d, want 3 and 1", oneOfThree.Terms, oneOfThree.Required)
	}
	if !containsID(resultIDs(oneOfThree), "both") {
		t.Fatalf("the fallback rung should rescue a one-term match, got %v", resultIDs(oneOfThree))
	}

	// "split" has both words but not adjacent; no amount of slack lets it through.
	relaxedPhrase := searchIDs(t, idx, Query{Text: `"plumber invoice" paid`, UserID: "u1", Relaxed: true})
	if containsID(relaxedPhrase, "split") {
		t.Fatalf("relaxed must not drop a quoted phrase, got %v", relaxedPhrase)
	}
	if !containsID(relaxedPhrase, "both") {
		t.Fatalf("relaxed phrase should still match, got %v", relaxedPhrase)
	}
}

func TestSearchRelaxedFuzzyMatchesTypos(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "invoice", map[string]any{
		FieldUser:    "u1",
		FieldTitle:   "Versicherung Police",
		FieldOCRText: "Beitragsrechnung 2024 für die Hausratversicherung, Vertragsnummer 4711.",
	})

	// One transposed letter. Strict matching cannot reach it.
	if hits := searchIDs(t, idx, Query{Text: "Versicherugn", UserID: "u1"}); len(hits) != 0 {
		t.Fatalf("strict should not match a typo, got %v", hits)
	}
	hits := searchIDs(t, idx, Query{Text: "Versicherugn", UserID: "u1", Relaxed: true})
	if !containsID(hits, "invoice") {
		t.Fatalf("relaxed should match one edit away, got %v", hits)
	}

	// Short words get no slack: one edit from "Pole" reaches half the archive.
	if hits := searchIDs(t, idx, Query{Text: "Pole", UserID: "u1", Relaxed: true}); len(hits) != 0 {
		t.Fatalf("short terms must stay exact, got %v", hits)
	}
	// Nor numbers: 4712 is a different contract, not a misspelt one.
	if hits := searchIDs(t, idx, Query{Text: "4712", UserID: "u1", Relaxed: true}); len(hits) != 0 {
		t.Fatalf("terms with digits must stay exact, got %v", hits)
	}
}

func TestSearchRelaxedRanksExactAboveFuzzy(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "exact", map[string]any{
		FieldUser:    "u1",
		FieldTitle:   "Versicherung",
		FieldOCRText: "Versicherung",
	})
	mustPut(t, idx, "fuzzy", map[string]any{
		FieldUser:    "u1",
		FieldTitle:   "Versicherunh",
		FieldOCRText: "Versicherunh",
	})

	// The fuzzy leg only exists on the fallback rung, so the query has to be
	// one the first rung cannot answer.
	res := mustSearch(t, idx, Query{Text: "Versicherung Zahnarztrechnung", UserID: "u1", Relaxed: true})
	if res.Required != 1 {
		t.Fatalf("expected the fallback rung, required=%d", res.Required)
	}
	hits := resultIDs(res)
	if len(hits) != 2 {
		t.Fatalf("relaxed should reach both, got %v", hits)
	}
	if hits[0] != "exact" {
		t.Fatalf("exact match must outrank the fuzzy one, got %v", hits)
	}
}

func TestSearchHighlightReturnsFragments(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "doc1", map[string]any{
		FieldUser:  "u1",
		FieldTitle: "Invoice",
		FieldOCRText: "Preface text. The plumber invoice for the leak was paid in July. " +
			strings.Repeat("Filler sentence with nothing of interest. ", 40) +
			"A second plumber visit followed in September.",
	})

	res, err := idx.Search(Query{Text: "plumber", UserID: "u1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Hits) != 1 {
		t.Fatalf("hits=%d", len(res.Hits))
	}
	hit := res.Hits[0]
	if len(hit.OCRFragments) == 0 {
		t.Fatal("expected at least one OCR fragment")
	}
	if hit.OCRSnippet != hit.OCRFragments[0] {
		t.Fatalf("snippet %q should be the first fragment %q", hit.OCRSnippet, hit.OCRFragments[0])
	}
	for _, frag := range hit.OCRFragments {
		if strings.Contains(frag, "<mark>") {
			t.Fatalf("fragments should be plain text: %q", frag)
		}
	}
}

func TestSearchOwnerIsolation(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "mine", map[string]any{
		FieldUser:  "u1",
		FieldTitle: "Secret lease",
	})
	mustPut(t, idx, "theirs", map[string]any{
		FieldUser:  "u2",
		FieldTitle: "Secret lease",
	})

	mine := searchIDs(t, idx, Query{Text: "lease", UserID: "u1"})
	if !containsID(mine, "mine") || containsID(mine, "theirs") {
		t.Fatalf("owner scope: %v", mine)
	}

	all := searchIDs(t, idx, Query{Text: "lease"})
	if !containsID(all, "mine") || !containsID(all, "theirs") {
		t.Fatalf("superuser should see both: %v", all)
	}
}

func TestSearchTagNameAndDateRange(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "tagged", map[string]any{
		FieldUser:         "u1",
		FieldTags:         []string{"tag1"},
		FieldTagNames:     "filter-tag-abc",
		FieldDocumentDate: time.Date(2024, 7, 15, 0, 0, 0, 0, time.UTC),
		FieldTitle:        "Tagged invoice",
	})
	mustPut(t, idx, "other", map[string]any{
		FieldUser:         "u1",
		FieldTags:         []string{},
		FieldTagNames:     "",
		FieldDocumentDate: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		FieldTitle:        "Other invoice",
	})

	byTag := searchIDs(t, idx, Query{Text: "filter-tag-abc", UserID: "u1"})
	if !containsID(byTag, "tagged") || containsID(byTag, "other") {
		t.Fatalf("tag name search: %v", byTag)
	}

	byTagID := searchIDs(t, idx, Query{Text: "invoice", UserID: "u1", TagIDs: []string{"tag1"}})
	if !containsID(byTagID, "tagged") || containsID(byTagID, "other") {
		t.Fatalf("tag id filter: %v", byTagID)
	}

	inRange := searchIDs(t, idx, Query{
		Text:     "invoice",
		UserID:   "u1",
		DateFrom: "2024-07-01",
		DateTo:   "2024-07-31",
	})
	if !containsID(inRange, "tagged") || containsID(inRange, "other") {
		t.Fatalf("date range: %v", inRange)
	}
}

func TestSearchAllTagIDsRequiresEveryTag(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "both", map[string]any{
		FieldUser:  "u1",
		FieldTags:  []string{"tag1", "tag2"},
		FieldTitle: "Both invoice",
	})
	mustPut(t, idx, "one", map[string]any{
		FieldUser:  "u1",
		FieldTags:  []string{"tag1"},
		FieldTitle: "One invoice",
	})

	all := searchIDs(t, idx, Query{Text: "invoice", UserID: "u1", AllTagIDs: []string{"tag1", "tag2"}})
	if !containsID(all, "both") || containsID(all, "one") {
		t.Fatalf("all-tag filter should keep only the document carrying both: %v", all)
	}

	anyOf := searchIDs(t, idx, Query{Text: "invoice", UserID: "u1", TagIDs: []string{"tag1", "tag2"}})
	if !containsID(anyOf, "both") || !containsID(anyOf, "one") {
		t.Fatalf("TagIDs stays any-of for the agent tool: %v", anyOf)
	}
}

func TestSearchHighlightSnippet(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "doc1", map[string]any{
		FieldUser:    "u1",
		FieldTitle:   "Invoice",
		FieldOCRText: "Preface text. The plumber invoice for the leak was paid in July. Trailing notes.",
	})

	res, err := idx.Search(Query{Text: "plumber", UserID: "u1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Hits) != 1 {
		t.Fatalf("hits=%d", len(res.Hits))
	}
	if !strings.Contains(strings.ToLower(res.Hits[0].OCRSnippet), "plumber") {
		t.Fatalf("expected plumber in snippet %q", res.Hits[0].OCRSnippet)
	}
	if strings.Contains(res.Hits[0].OCRSnippet, "<mark>") {
		t.Fatalf("snippet should be plain text: %q", res.Hits[0].OCRSnippet)
	}
}

func TestSearchStatusFilter(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "done", map[string]any{
		FieldUser:             "u1",
		FieldProcessingStatus: "completed",
		FieldTitle:            "Done invoice",
	})
	mustPut(t, idx, "pending", map[string]any{
		FieldUser:             "u1",
		FieldProcessingStatus: "pending",
		FieldTitle:            "Pending invoice",
	})

	hits := searchIDs(t, idx, Query{Text: "invoice", UserID: "u1", ProcessingStatus: "completed"})
	if !containsID(hits, "done") || containsID(hits, "pending") {
		t.Fatalf("status filter: %v", hits)
	}
}

// Searching from the Inbox has to narrow to the same set the Inbox lists, or a
// query there would turn up documents the list itself does not hold.
func TestSearchUnfinishedStatusFilter(t *testing.T) {
	idx := testIndex(t)
	for id, status := range map[string]string{
		"done":      models.DocStatusCompleted,
		"queued":    models.DocStatusPending,
		"working":   models.DocStatusProcessing,
		"broken":    models.DocStatusFailed,
		"cancelled": models.DocStatusCancelled,
		"doubtful":  models.DocStatusNeedsReview,
	} {
		mustPut(t, idx, id, map[string]any{
			FieldUser:             "u1",
			FieldProcessingStatus: status,
			FieldTitle:            "Invoice",
		})
	}

	hits := searchIDs(t, idx, Query{
		Text:             "invoice",
		UserID:           "u1",
		ProcessingStatus: models.StatusFilterUnfinished,
	})
	if containsID(hits, "done") {
		t.Fatalf("the Inbox must not hold a completed document: %v", hits)
	}
	for _, id := range []string{"queued", "working", "broken", "cancelled", "doubtful"} {
		if !containsID(hits, id) {
			t.Fatalf("missing %q from the unfinished set: %v", id, hits)
		}
	}
}

func TestMappingVersionRebuild(t *testing.T) {
	dir := t.TempDir()
	idx := New()
	if err := idx.Open(dir); err != nil {
		t.Fatal(err)
	}
	mustPut(t, idx, "keep", map[string]any{FieldUser: "u1", FieldTitle: "hello"})
	if err := idx.Close(); err != nil {
		t.Fatal(err)
	}

	versionPath := filepath.Join(dir, "bleve", "mapping.version")
	if err := os.WriteFile(versionPath, []byte("stale\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	idx2 := New()
	if err := idx2.Open(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = idx2.Close() })
	if !idx2.NeedsRebuild() {
		t.Fatal("expected rebuild after mapping version mismatch")
	}
	if b, err := os.ReadFile(versionPath); err != nil {
		t.Fatalf("version file should remain until rebuild succeeds: %v", err)
	} else if strings.TrimSpace(string(b)) == MappingVersion {
		t.Fatal("Open must not commit MappingVersion before rebuild completes")
	}
	hits := searchIDs(t, idx2, Query{Text: "hello", UserID: "u1"})
	if len(hits) != 0 {
		t.Fatalf("stale index should have been wiped, got %v", hits)
	}
}

func TestParseQueryParts(t *testing.T) {
	got := parseQueryParts(`plumber "invoice paid" leak`)
	if len(got) != 3 {
		t.Fatalf("parts=%v", got)
	}
	if got[0].phrase || got[0].text != "plumber" {
		t.Fatalf("part0=%+v", got[0])
	}
	if !got[1].phrase || got[1].text != "invoice paid" {
		t.Fatalf("part1=%+v", got[1])
	}
	if got[2].text != "leak" {
		t.Fatalf("part2=%+v", got[2])
	}
}

func TestHasPhrase(t *testing.T) {
	for text, want := range map[string]bool{
		`"auto1"`:                true,
		`plumber "invoice paid"`: true,
		`auto1`:                  false,
		`"unclosed phrase`:       false,
		`""`:                     false,
	} {
		if got := HasPhrase(text); got != want {
			t.Errorf("HasPhrase(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestEmptyQuerySkipsIndex(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "doc", map[string]any{FieldUser: "u1", FieldTitle: "x"})
	res, err := idx.Search(Query{Text: "   ", UserID: "u1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Hits) != 0 || res.Total != 0 {
		t.Fatalf("empty query should not search: %+v", res)
	}
}

func sampleDoc(title string) map[string]any {
	return map[string]any{
		FieldUser:  "u1",
		FieldTitle: title,
	}
}

func TestRebuildKeepsLiveIndexOnFailure(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "keep", sampleDoc("hello"))

	t.Cleanup(func() { indexAllHook = nil })
	indexAllHook = func(core.App, bleve.Index) (int, error) {
		return 0, errors.New("injected mid-rebuild failure")
	}

	if _, err := idx.Rebuild(nil); err == nil {
		t.Fatal("expected rebuild error")
	}
	if !idx.Ready() {
		t.Fatal("live index should remain ready after failed rebuild")
	}
	hits := searchIDs(t, idx, Query{Text: "hello", UserID: "u1"})
	if !containsID(hits, "keep") {
		t.Fatalf("expected original docs after failed rebuild, got %v", hits)
	}
}

func TestConcurrentRebuildsSerialize(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "keep", sampleDoc("hello"))

	t.Cleanup(func() { indexAllHook = nil })
	indexAllHook = func(_ core.App, b bleve.Index) (int, error) {
		time.Sleep(30 * time.Millisecond)
		if err := b.Index("keep", sampleDoc("hello")); err != nil {
			return 0, err
		}
		return 1, nil
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	wg.Add(2)
	for n := range 2 {

		go func() {
			defer wg.Done()
			_, errs[n] = idx.Rebuild(nil)
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("rebuild %d: %v", i, err)
		}
	}
	if !idx.Ready() {
		t.Fatal("index not ready after concurrent rebuilds")
	}
	hits := searchIDs(t, idx, Query{Text: "hello", UserID: "u1"})
	if !containsID(hits, "keep") {
		t.Fatalf("expected keep after concurrent rebuilds, got %v", hits)
	}
}

func TestPutWaitsForRebuildThenHitsNewIndex(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "keep", sampleDoc("hello"))

	entered := make(chan struct{})
	release := make(chan struct{})
	t.Cleanup(func() { indexAllHook = nil })
	indexAllHook = func(_ core.App, b bleve.Index) (int, error) {
		close(entered)
		<-release
		if err := b.Index("keep", sampleDoc("hello")); err != nil {
			return 0, err
		}
		return 1, nil
	}

	rebuildDone := make(chan error, 1)
	go func() {
		_, err := idx.Rebuild(nil)
		rebuildDone <- err
	}()
	<-entered

	putDone := make(chan error, 1)
	go func() {
		putDone <- idx.Put("late", sampleDoc("hello late"))
	}()

	select {
	case err := <-putDone:
		t.Fatalf("put completed during rebuild: %v", err)
	case <-time.After(40 * time.Millisecond):
	}

	close(release)
	if err := <-rebuildDone; err != nil {
		t.Fatalf("rebuild: %v", err)
	}
	if err := <-putDone; err != nil {
		t.Fatalf("put after rebuild: %v", err)
	}

	hits := searchIDs(t, idx, Query{Text: "hello", UserID: "u1"})
	if !containsID(hits, "keep") || !containsID(hits, "late") {
		t.Fatalf("expected keep and late after rebuild, got %v", hits)
	}
}

func TestEnqueueDrainsAndOrders(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "doc", sampleDoc("queued hello"))

	// A later delete must win over the earlier state once the queue drains.
	idx.EnqueueDelete("doc")
	idx.WaitIdle()
	if hits := searchIDs(t, idx, Query{Text: "queued", UserID: "u1"}); len(hits) != 0 {
		t.Fatalf("expected delete to apply after WaitIdle, got %v", hits)
	}
}

func TestConcurrentEnqueueAndSearch(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "doc", sampleDoc("racing hello"))

	// Regression: WaitIdle used to wg.Wait concurrently with wg.Add in the
	// enqueue path, an illegal WaitGroup reuse that could panic under load.
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for range 50 {
				idx.EnqueueDelete("ghost")
			}
		}()
		go func() {
			defer wg.Done()
			for range 50 {
				if _, err := idx.Search(Query{Text: "racing", UserID: "u1"}); err != nil {
					t.Errorf("search: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
	idx.WaitIdle()
}

func TestIDsByKeywordPaginates(t *testing.T) {
	idx := testIndex(t)
	prev := lookupPageSize
	lookupPageSize = 2
	t.Cleanup(func() { lookupPageSize = prev })

	for i := range 5 {
		id := fmt.Sprintf("d%d", i)
		mustPut(t, idx, id, map[string]any{
			FieldUser:  "u1",
			FieldTags:  []string{"tag-wide"},
			FieldTitle: id,
		})
	}

	ids, err := idx.IDsByKeyword(FieldTags, "tag-wide")
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 5 {
		t.Fatalf("expected 5 ids across pages, got %v", ids)
	}
}

// The query shape that motivated relaxed matching: alternative names for one
// thing, which strict AND asks a document to be all of at once.
const synonymBag = "purchase order receipt invoice payment amount"

func mustSearch(t *testing.T, idx *Index, q Query) Result {
	t.Helper()
	res, err := idx.Search(q)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	return res
}

func resultIDs(res Result) []string {
	ids := make([]string, 0, len(res.Hits))
	for _, h := range res.Hits {
		ids = append(ids, h.ID)
	}
	return ids
}

func ocrDoc(title, ocr string) map[string]any {
	return map[string]any{
		FieldUser:    "u1",
		FieldTitle:   title,
		FieldOCRText: ocr,
	}
}

func putSynonymBagDocs(t *testing.T, idx *Index) {
	t.Helper()
	mustPut(t, idx, "po", ocrDoc("Purchase order 4711", "Bestellung an den Lieferanten"))
	mustPut(t, idx, "rcpt", ocrDoc("Receipt", "Kassenbon vom Baumarkt"))
	mustPut(t, idx, "inv", ocrDoc("Invoice", "Rechnung des Klempners"))
	mustPut(t, idx, "pay", ocrDoc("Payment confirmation", "Ueberweisung ausgefuehrt"))
}

func TestRelaxedFindsSynonymBag(t *testing.T) {
	idx := testIndex(t)
	putSynonymBagDocs(t, idx)

	strict := mustSearch(t, idx, Query{Text: synonymBag, UserID: "u1"})
	if len(strict.Hits) != 0 {
		t.Fatalf("strict AND should find nothing for a synonym bag, got %v", resultIDs(strict))
	}
	if strict.Terms != 0 || strict.Required != 0 {
		t.Fatalf("strict path should not report term counts: %+v", strict)
	}

	relaxed := mustSearch(t, idx, Query{Text: synonymBag, UserID: "u1", Relaxed: true})
	for _, want := range []string{"po", "rcpt", "inv", "pay"} {
		if !containsID(resultIDs(relaxed), want) {
			t.Fatalf("relaxed should find %s, got %v", want, resultIDs(relaxed))
		}
	}
	if relaxed.Terms != 6 || relaxed.Required != 1 {
		t.Fatalf("terms=%d required=%d, want 6 and 1", relaxed.Terms, relaxed.Required)
	}
}

// The guard against "simplifying" the ladder into a single min=1 query.
func TestRelaxedTierAKeepsPrecision(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "all", ocrDoc("Plumber invoice", "Paid the plumber invoice in July"))
	mustPut(t, idx, "one", ocrDoc("Plumber visit", "The plumber came by"))

	res := mustSearch(t, idx, Query{Text: "plumber invoice july", UserID: "u1", Relaxed: true})
	if !containsID(resultIDs(res), "all") {
		t.Fatalf("should match the document carrying every term, got %v", resultIDs(res))
	}
	if containsID(resultIDs(res), "one") {
		t.Fatalf("one term out of three should not be enough while better hits exist: %v", resultIDs(res))
	}
	if res.Required != 2 {
		t.Fatalf("required=%d, want 2 of 3", res.Required)
	}
}

// Pins bleve's disjunction coord factor (countMatch/countTotal): without it the
// fallback rung is unordered noise, so a bleve upgrade dropping it fails here.
func TestRelaxedRanksMoreTermsFirst(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "many", ocrDoc("Ledger", "purchase order receipt invoice"))
	mustPut(t, idx, "few", ocrDoc("Ledger", "amount"))

	res := mustSearch(t, idx, Query{Text: synonymBag, UserID: "u1", Relaxed: true})
	if res.Required != 1 {
		t.Fatalf("expected the fallback rung, required=%d", res.Required)
	}
	if len(res.Hits) != 2 {
		t.Fatalf("hits=%v", resultIDs(res))
	}
	if res.Hits[0].ID != "many" {
		t.Fatalf("the document carrying more terms should rank first, got %v", resultIDs(res))
	}
}

func TestRelaxedKeepsPhraseMandatory(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "phrase", ocrDoc("Ledger", "purchase order for one invoice"))
	mustPut(t, idx, "loose", ocrDoc("Ledger", "invoice receipt payment"))

	res := mustSearch(t, idx, Query{
		Text:    `"purchase order" invoice receipt payment`,
		UserID:  "u1",
		Relaxed: true,
	})
	if !containsID(resultIDs(res), "phrase") {
		t.Fatalf("should match the document containing the phrase, got %v", resultIDs(res))
	}
	if containsID(resultIDs(res), "loose") {
		t.Fatalf("a quoted phrase stays mandatory in every rung, got %v", resultIDs(res))
	}
}

func TestRelaxedDemotesUnclosedQuote(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "inv", ocrDoc("Invoice", "Rechnung des Klempners"))

	unbalanced := `invoice "purchase order`

	strict := mustSearch(t, idx, Query{Text: unbalanced, UserID: "u1"})
	if len(strict.Hits) != 0 {
		t.Fatalf("strict path still honours the phrase, got %v", resultIDs(strict))
	}

	relaxed := mustSearch(t, idx, Query{Text: unbalanced, UserID: "u1", Relaxed: true})
	if !containsID(resultIDs(relaxed), "inv") {
		t.Fatalf("an unterminated quote is a typo, not an instruction: %v", resultIDs(relaxed))
	}
}

func TestRelaxedFuzzyOnlyInFallback(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "inv", ocrDoc("Invoice", "Paid the plumber invoice"))
	mustPut(t, idx, "ref", ocrDoc("Reference 12346", "Order reference"))
	mustPut(t, idx, "bill", ocrDoc("Bill", "The bill arrived"))

	typo := mustSearch(t, idx, Query{Text: "invoce", UserID: "u1", Relaxed: true})
	if !containsID(resultIDs(typo), "inv") {
		t.Fatalf("one edit of slack should reach invoice, got %v", resultIDs(typo))
	}

	digits := mustSearch(t, idx, Query{Text: "12345", UserID: "u1", Relaxed: true})
	if len(digits.Hits) != 0 {
		t.Fatalf("digits must not match fuzzily, got %v", resultIDs(digits))
	}

	// Too short for fuzzy, and a prefix of nothing indexed, so no prefix leg
	// stands in for the absent fuzzy one.
	short := mustSearch(t, idx, Query{Text: "bll", UserID: "u1", Relaxed: true})
	if len(short.Hits) != 0 {
		t.Fatalf("short terms must not match fuzzily, got %v", resultIDs(short))
	}

	// A query that matches exactly is answered on the first rung, at the
	// stricter floor.
	exact := mustSearch(t, idx, Query{Text: "plumber invoice", UserID: "u1", Relaxed: true})
	if !containsID(resultIDs(exact), "inv") {
		t.Fatalf("exact query should match, got %v", resultIDs(exact))
	}
	if exact.Required != 2 {
		t.Fatalf("required=%d, want the strict floor of 2", exact.Required)
	}
}

func TestRelaxedRespectsFilters(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "mine", map[string]any{
		FieldUser:         "u1",
		FieldTitle:        "Invoice",
		FieldDocumentDate: time.Date(2024, 7, 15, 0, 0, 0, 0, time.UTC),
	})
	mustPut(t, idx, "stale", map[string]any{
		FieldUser:         "u1",
		FieldTitle:        "Receipt",
		FieldDocumentDate: time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	mustPut(t, idx, "theirs", map[string]any{
		FieldUser:         "u2",
		FieldTitle:        "Invoice",
		FieldDocumentDate: time.Date(2024, 7, 15, 0, 0, 0, 0, time.UTC),
	})

	owned := mustSearch(t, idx, Query{Text: synonymBag, UserID: "u1", Relaxed: true})
	if containsID(resultIDs(owned), "theirs") {
		t.Fatalf("relaxing text must never relax ownership: %v", resultIDs(owned))
	}

	dated := mustSearch(t, idx, Query{
		Text:     synonymBag,
		UserID:   "u1",
		DateFrom: "2024-07-01",
		DateTo:   "2024-07-31",
		Relaxed:  true,
	})
	if !containsID(resultIDs(dated), "mine") || containsID(resultIDs(dated), "stale") {
		t.Fatalf("date range must survive both rungs: %v", resultIDs(dated))
	}
}

// Paging past the end of a result set empties the hit slice; widening the
// query there would swap the corpus under the caller.
func TestRelaxedDoesNotEscalatePastEnd(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "all", ocrDoc("Plumber invoice", "Paid the plumber invoice"))
	mustPut(t, idx, "one", ocrDoc("Plumber visit", "The plumber came by"))

	res := mustSearch(t, idx, Query{Text: "plumber invoice", UserID: "u1", Relaxed: true, Offset: 10})
	if len(res.Hits) != 0 {
		t.Fatalf("offset past the end should be empty, got %v", resultIDs(res))
	}
	if res.Total != 1 {
		t.Fatalf("total=%d, want the first rung's 1", res.Total)
	}
	if res.Required != 2 {
		t.Fatalf("required=%d, want no escalation", res.Required)
	}
}

func TestRelaxedFallbackLimit(t *testing.T) {
	idx := testIndex(t)
	terms := []string{"purchase", "order", "receipt", "invoice", "payment", "amount"}
	for n := range 15 {
		mustPut(t, idx, fmt.Sprintf("doc%02d", n), ocrDoc("Ledger", terms[n%len(terms)]))
	}

	res := mustSearch(t, idx, Query{Text: synonymBag, UserID: "u1", Relaxed: true, Limit: MaxSearchLimit})
	if res.Required != 1 {
		t.Fatalf("expected the fallback rung, required=%d", res.Required)
	}
	if len(res.Hits) != relaxedFallbackLimit {
		t.Fatalf("hits=%d, want the fallback cap of %d", len(res.Hits), relaxedFallbackLimit)
	}
	if res.Total != 15 {
		t.Fatalf("total=%d, want all 15 reported", res.Total)
	}
}

func TestMinShouldMatch(t *testing.T) {
	for _, tc := range []struct{ n, want int }{
		{0, 0}, {1, 1}, {2, 2}, {3, 2}, {4, 3}, {5, 4}, {6, 5}, {10, 7},
	} {
		if got := minShouldMatch(tc.n); got != tc.want {
			t.Errorf("minShouldMatch(%d)=%d, want %d", tc.n, got, tc.want)
		}
	}
}

// The timeline's "No date" row: the filter has to answer on a missing field.
func TestSearchUndatedFilter(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "dated", map[string]any{
		FieldUser:         "u1",
		FieldDocumentDate: time.Date(2024, 7, 15, 0, 0, 0, 0, time.UTC),
		FieldTitle:        "Dated invoice",
	})
	mustPut(t, idx, "undated", map[string]any{
		FieldUser:  "u1",
		FieldTitle: "Undated invoice",
	})

	ids := searchIDs(t, idx, Query{Text: "invoice", UserID: "u1", Undated: true})
	if !containsID(ids, "undated") || containsID(ids, "dated") {
		t.Fatalf("undated filter: %v", ids)
	}

	both := searchIDs(t, idx, Query{Text: "invoice", UserID: "u1"})
	if !containsID(both, "undated") || !containsID(both, "dated") {
		t.Fatalf("unfiltered: %v", both)
	}
}

func TestSearchUntaggedFilter(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "tagged", map[string]any{
		FieldUser:  "u1",
		FieldTags:  []string{"tag1"},
		FieldTitle: "Tagged invoice",
	})
	mustPut(t, idx, "untagged", map[string]any{
		FieldUser:  "u1",
		FieldTags:  []string{},
		FieldTitle: "Untagged invoice",
	})

	ids := searchIDs(t, idx, Query{Text: "invoice", UserID: "u1", Untagged: true})
	if !containsID(ids, "untagged") || containsID(ids, "tagged") {
		t.Fatalf("untagged filter: %v", ids)
	}

	both := searchIDs(t, idx, Query{Text: "invoice", UserID: "u1"})
	if !containsID(both, "untagged") || !containsID(both, "tagged") {
		t.Fatalf("unfiltered: %v", both)
	}
}

// A half-spelled word must reach the word it starts. Strict mode, because the
// Documents page never relaxes.
func TestSearchMatchesWordPrefix(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "amazon", map[string]any{
		FieldUser:    "u1",
		FieldTitle:   "Order confirmation",
		FieldSummary: "Amazon delivered the monitor stand",
	})
	mustPut(t, idx, "other", map[string]any{
		FieldUser:    "u1",
		FieldTitle:   "Gas bill",
		FieldSummary: "Quarterly reading from the meter",
	})

	// "ama" is the three-rune floor; the comma is what a real search box
	// collects when someone types a list.
	for _, typed := range []string{"ama", "amaz", "amazo", "amazon", "Amaz", "amaz,"} {
		hits := searchIDs(t, idx, Query{Text: typed, UserID: "u1"})
		if !containsID(hits, "amazon") {
			t.Fatalf("%q should reach Amazon, got %v", typed, hits)
		}
		if containsID(hits, "other") {
			t.Fatalf("%q should not match an unrelated document, got %v", typed, hits)
		}
	}

	// A prefix leg widens each term; it never drops one.
	both := searchIDs(t, idx, Query{Text: "amaz monit", UserID: "u1"})
	if !containsID(both, "amazon") {
		t.Fatalf("both prefixes present, got %v", both)
	}
	if hits := searchIDs(t, idx, Query{Text: "amaz gas", UserID: "u1"}); len(hits) != 0 {
		t.Fatalf("prefixes from different documents must not match, got %v", hits)
	}

	if hits := searchIDs(t, idx, Query{Text: "am", UserID: "u1"}); len(hits) != 0 {
		t.Fatalf("a two-letter prefix should not match, got %v", hits)
	}
}

// The compound case this buys on a German archive, in OCR text rather than
// metadata: no stemmer can split Rechnungsnummer, a prefix reaches it.
func TestSearchPrefixMatchesGermanCompound(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "de", ocrDoc("Handwerker", "Die Rechnungsnummer lautet 4711"))

	if hits := searchIDs(t, idx, Query{Text: "Rechnung", UserID: "u1"}); !containsID(hits, "de") {
		t.Fatalf("Rechnung should reach Rechnungsnummer, got %v", hits)
	}
}

func TestSearchPrefixSkipsDigits(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "y2024", ocrDoc("Steuerbescheid", "Fällig 2024 nach Abzug"))

	if hits := searchIDs(t, idx, Query{Text: "202", UserID: "u1"}); len(hits) != 0 {
		t.Fatalf("a digit prefix must not match a year, got %v", hits)
	}
	if hits := searchIDs(t, idx, Query{Text: "2024", UserID: "u1"}); !containsID(hits, "y2024") {
		t.Fatalf("the whole number should still match, got %v", hits)
	}
}

// Prefix hits live on a widening rung, so they cannot appear beside exact ones,
// including across fields where a title prefix would outscore an exact OCR hit.
func TestSearchPrefixOnlyWhenExactFindsNothing(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "exact", ocrDoc("Quarterly report", "the form was signed"))
	mustPut(t, idx, "prefixed", map[string]any{
		FieldUser:  "u1",
		FieldTitle: "Formation documents",
	})

	hits := searchIDs(t, idx, Query{Text: "form", UserID: "u1"})
	if !containsID(hits, "exact") {
		t.Fatalf("the exact match must be found, got %v", hits)
	}
	if containsID(hits, "prefixed") {
		t.Fatalf("a prefix hit must not join an exact one, got %v", hits)
	}

	if hits := searchIDs(t, idx, Query{Text: "forma", UserID: "u1"}); !containsID(hits, "prefixed") {
		t.Fatalf("the widening rung should find Formation, got %v", hits)
	}
}

// Counting and listing run the same ladder, so a grouped count cannot report
// zero for the page the user is looking at.
func TestCountAndMatchingIDsFollowPrefixRung(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "amazon", ocrDoc("Order", "Amazon delivered the stand"))

	total, err := idx.CountMatching(Query{Text: "amaz", UserID: "u1"})
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if total != 1 {
		t.Fatalf("count=%d, want 1", total)
	}
	ids, total, _, err := idx.MatchingIDs(Query{Text: "amaz", UserID: "u1"}, 10)
	if err != nil {
		t.Fatalf("matching ids: %v", err)
	}
	if total != 1 || !containsID(ids, "amazon") {
		t.Fatalf("ids=%v total=%d, want the Amazon document", ids, total)
	}
}

func TestMatchesAmongChecksTextAndFilters(t *testing.T) {
	idx := testIndex(t)
	dated := ocrDoc("Invoice", "insurance premium")
	dated[FieldDocumentDate] = time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	mustPut(t, idx, "dated", dated)
	mustPut(t, idx, "undated", ocrDoc("Invoice", "insurance premium"))
	mustPut(t, idx, "other", ocrDoc("Letter", "a recipe for bread"))
	mustPut(t, idx, "unasked", ocrDoc("Invoice", "insurance premium claim"))
	mustPut(t, idx, "plural", ocrDoc("Invoice", "claims"))

	asked := []string{"dated", "undated", "other", "plural"}
	for name, tc := range map[string]struct {
		q    Query
		want []string
	}{
		"text":             {Query{Text: "insurance"}, []string{"dated", "undated"}},
		"text and a date":  {Query{Text: "insurance", DateFrom: "2025-01-01"}, []string{"dated"}},
		"strict":           {Query{Text: "insurance bread"}, nil},
		"relaxed":          {Query{Text: "insurance premium bread", Relaxed: true}, []string{"dated", "undated"}},
		"only by widening": {Query{Text: "claim"}, nil},
		"widened anyway":   {Query{Text: "claim", ExcludeIDs: []string{"unasked"}}, []string{"plural"}},
		"another's search": {Query{Text: "insurance", UserID: "nobody"}, nil},
	} {
		got, err := idx.MatchesAmong(tc.q, asked)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		slices.Sort(got)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: matched %v, want %v", name, got, tc.want)
		}
	}
}

func TestExcludedIDsAreNeitherCountedNorListed(t *testing.T) {
	idx := testIndex(t)
	mustPut(t, idx, "original", ocrDoc("Invoice", "insurance premium"))
	mustPut(t, idx, "copy", ocrDoc("Invoice", "insurance premium"))

	q := Query{Text: "insurance", UserID: "u1", ExcludeIDs: []string{"copy"}}
	total, err := idx.CountMatching(q)
	if err != nil || total != 1 {
		t.Fatalf("count = %d, %v, want the original alone", total, err)
	}
	ids, total, _, err := idx.MatchingIDs(q, 10)
	if err != nil || total != 1 || len(ids) != 1 || ids[0] != "original" {
		t.Fatalf("ids = %v of %d, %v, want the original alone", ids, total, err)
	}
}
