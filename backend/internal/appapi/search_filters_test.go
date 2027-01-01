package appapi

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"

	"lemmary/backend/internal/ai"
	"lemmary/backend/internal/chat"
	"lemmary/backend/internal/fulltext"
	"lemmary/backend/internal/models"
	"lemmary/backend/internal/worker"
)

func makeCorrespondents(t *testing.T, app core.App, owner string, names ...string) map[string]string {
	t.Helper()
	ids := map[string]string{}
	for _, name := range names {
		id, _, err := worker.EnsureOption(app, models.CorrespondentFieldID, owner, name)
		if err != nil {
			t.Fatal(err)
		}
		ids[id] = name
	}
	return ids
}

func TestFindOptionIDsMatchesShortWordsWhole(t *testing.T) {
	app := bootQueueApp(t)
	owner := makeQueueUser(t, app, "owner@example.com")
	names := makeCorrespondents(t, app, owner, "E.ON Energie", "Telekom Bonn", "Amazon EU", "H&M", "Bauhaus GmbH",
		"1&1 Telecom", "Finanzamt 12", "AOK - Die Gesundheitskasse Bayern", "Stadtwerke München", "中国银行 北京分行")

	for asked, want := range map[string][]string{
		"E.ON":               {"E.ON Energie"},
		"e on":               {"E.ON Energie"},
		"H&M":                {"H&M"},
		"H & M":              {"H&M"},
		"1&1":                {"1&1 Telecom"},
		"telekom":            {"Telekom Bonn"},
		"AOK Bayern":         {"AOK - Die Gesundheitskasse Bayern"},
		"STADTWERKE MÜNCHEN": {"Stadtwerke München"},
		"北京 银行":              {"中国银行 北京分行"},
		"zzz":                nil,
		"&":                  {"1&1 Telecom", "H&M"},
	} {
		ids, err := findOptionIDs(app, models.CorrespondentFieldID, asked, []string{owner})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, id := range ids {
			got = append(got, names[id])
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%q found %v, want %v", asked, got, want)
		}
	}
}

func openIndex(t *testing.T, docs ...*core.Record) *fulltext.Index {
	t.Helper()
	idx := fulltext.New()
	if err := idx.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = idx.Close() })
	for _, doc := range docs {
		if err := idx.Put(doc.Id, map[string]any{
			fulltext.FieldUser: doc.GetString("user"), fulltext.FieldTitle: doc.GetString("title"), fulltext.FieldOCRText: doc.GetString("ocr_text"),
		}); err != nil {
			t.Fatal(err)
		}
	}
	return idx
}

func shareDocument(t *testing.T, app core.App, document, reader string) {
	t.Helper()
	shares, err := app.FindCollectionByNameOrId(CollectionShares)
	if err != nil {
		t.Fatal(err)
	}
	grant := core.NewRecord(shares)
	grant.Set("document", document)
	grant.Set("user", reader)
	if err := app.Save(grant); err != nil {
		t.Fatal(err)
	}
}

// What a failed filter answers with is read by whoever asked: their own names,
// nearest first, and never those of an account that shared one document.
func TestUnresolvedFilterListsOnlyTheCallersNames(t *testing.T) {
	app := bootQueueApp(t)
	reader := makeQueueUser(t, app, "reader@example.com")
	sharer := makeQueueUser(t, app, "sharer@example.com")
	shared := makeQueueDocument(t, app, sharer, models.DocStatusCompleted, "shared invoice")
	shareDocument(t, app, shared.Id, reader)
	makeCorrespondents(t, app, sharer, "Dr. Private Oncology")
	var mine []string
	for i := range maxListedNames {
		mine = append(mine, fmt.Sprintf("Agency %03d", i))
	}
	makeCorrespondents(t, app, reader, append(mine, "Vodafone GmbH")...)
	makeQueueTag(t, app, reader, "insurance")
	r := &agentRetriever{app: app, userID: reader, idx: openIndex(t, shared)}

	_, err := r.search(context.Background(), ai.SearchDocumentsArgs{Query: "invoice", Correspondent: "Vodafone Deutschland", Tags: []string{"insurance"}})
	if err == nil {
		t.Fatal("a filter naming nothing must not search")
	}
	message := err.Error()
	if strings.Contains(message, "Oncology") {
		t.Fatalf("another account's correspondent was listed: %s", message)
	}
	if !strings.Contains(message, "150 closest of 151 existing correspondents: Vodafone GmbH | ") {
		t.Fatalf("want the nearest name first and the cut said: %s", message)
	}
	if strings.Contains(message, "existing tags") || strings.Contains(message, "Existing tags") || strings.Contains(message, "document types") {
		t.Fatalf("a filter that resolved, or was not asked for, was listed: %s", message)
	}

	_, err = r.search(context.Background(), ai.SearchDocumentsArgs{Query: "invoice", Tags: []string{"insurrance"}, DocumentType: "Letter"})
	if err == nil || !strings.Contains(err.Error(), "Existing tags: insurance.") || !strings.Contains(err.Error(), "There are no document types.") {
		t.Fatalf("unresolved tag and type: %v", err)
	}
}

// A possible duplicate is left out only while its original stands for it.
func TestPossibleDuplicatesHideBehindAReachableOriginal(t *testing.T) {
	app := bootQueueApp(t)
	owner := makeQueueUser(t, app, "owner@example.com")
	reader := makeQueueUser(t, app, "reader@example.com")
	original := makeQueueDocument(t, app, owner, models.DocStatusCompleted, "insurance premium 2026")
	copied := makeQueueDocument(t, app, owner, models.DocStatusNeedsReview, "insurance premium 2026")
	copied.Set("duplicate_of", original.Id)
	if err := app.Save(copied); err != nil {
		t.Fatal(err)
	}
	shareDocument(t, app, copied.Id, reader)
	idx := openIndex(t, original, copied)
	if err := idx.Put(copied.Id, map[string]any{fulltext.FieldUser: []string{owner, reader}, fulltext.FieldOCRText: "insurance premium 2026"}); err != nil {
		t.Fatal(err)
	}

	for name, tc := range map[string]struct {
		user  string
		scope []string
		want  string
	}{
		"both in reach":             {user: owner, want: original.Id},
		"superuser":                 {want: original.Id},
		"scoped to both":            {user: owner, scope: []string{original.Id, copied.Id}, want: original.Id},
		"scoped to the copy":        {user: owner, scope: []string{copied.Id}, want: copied.Id},
		"only the copy is readable": {user: reader, want: copied.Id},
	} {
		slices.Sort(tc.scope)
		r := &agentRetriever{app: app, userID: tc.user, idx: idx, scope: tc.scope, helper: &fakeHelper{}}
		ctx := context.Background()
		hits, err := r.search(ctx, ai.SearchDocumentsArgs{Query: "insurance"})
		if err != nil || len(hits) != 1 || hits[0].ID != tc.want {
			t.Errorf("%s: search = %+v, %v, want %s", name, hits, err, tc.want)
		}
		for _, args := range []ai.CountArgs{{}, {Query: "insurance"}, {GroupBy: "year"}, {Query: "insurance", GroupBy: "year"}} {
			counted, err := r.count(ctx, args)
			grouped := 0
			for _, group := range counted.Groups {
				grouped += group.Count
			}
			if err != nil || counted.Count != 1 || (args.GroupBy != "" && grouped != 1) {
				t.Errorf("%s: count(%+v) = %+v, %v, want 1", name, args, counted, err)
			}
		}
		surveyed, err := r.survey(ctx, ai.SurveyArgs{Query: "insurance", Question: "premium?"}, nil)
		if err != nil || surveyed.Candidates != 1 || len(surveyed.Rows) != 1 || surveyed.Rows[0].ID != tc.want {
			t.Errorf("%s: survey = %+v, %v, want %s", name, surveyed, err, tc.want)
		}
		// Named outright, a copy is read like any other document.
		picked, err := r.survey(ctx, ai.SurveyArgs{IDs: []string{copied.Id}, Question: "premium?"}, nil)
		if err != nil || picked.Surveyed != 1 {
			t.Errorf("%s: survey of the copy by id = %+v, %v", name, picked, err)
		}
	}

	// Working through the Inbox is what the listing is for.
	list, err := newMCPDocs(app, owner, "").list(context.Background(), mcpListArgs{Status: models.DocStatusNeedsReview})
	if err != nil || list.Total != 1 || len(list.Documents) != 1 || list.Documents[0].ID != copied.Id {
		t.Fatalf("documents waiting for review = %+v, %v, want the copy", list, err)
	}
}

// Every hit carries the passage that matched, the last of a full list too.
func TestSearchQuotesTheMatchPastTheFirstHits(t *testing.T) {
	app := bootQueueApp(t)
	owner := makeQueueUser(t, app, "owner@example.com")
	var docs []*core.Record
	for range 40 {
		docs = append(docs, makeQueueDocument(t, app, owner, models.DocStatusCompleted,
			strings.Repeat("Letterhead and greetings. ", 40)+"The deductible is 150 EUR. "+strings.Repeat("Kind regards. ", 40)))
	}
	hits, err := (&agentRetriever{app: app, userID: owner, idx: openIndex(t, docs...)}).search(context.Background(), ai.SearchDocumentsArgs{Query: "deductible"})
	if err != nil || len(hits) != len(docs) {
		t.Fatalf("hits = %d, %v, want %d", len(hits), err, len(docs))
	}
	for rank, hit := range hits {
		if len(hit.Passages) == 0 || !strings.Contains(hit.Passages[0].Text, "deductible") {
			t.Fatalf("hit %d does not quote the match: %+v", rank, hit.Passages)
		}
	}
}

// capturingAgent keeps what each research turn was given to replay.
type capturingAgent struct {
	ai.SearchAgent
	threads [][]ai.ThreadMessage
}

func (a *capturingAgent) SystemPrompt(ai.ResearchRequest) string { return "you are researching" }

func (a *capturingAgent) Research(_ context.Context, req ai.ResearchRequest, _ func(ai.ResearchEvent)) (ai.ResearchResult, error) {
	a.threads = append(a.threads, req.Thread)
	return ai.ResearchResult{Reply: "an answer"}, nil
}

func TestResearchTurnsReplayEarlierQuestionsAsTheyWereSent(t *testing.T) {
	app := bootQueueApp(t)
	owner := makeQueueUser(t, app, "owner@example.com")
	session, err := chat.CreateSession(app, chat.NewSession{UserID: owner, Kind: chat.KindSearch, Mode: chat.ModeResearch, FirstMessage: "q"})
	if err != nil {
		t.Fatal(err)
	}
	agent := &capturingAgent{}
	ask := func(question string, day time.Time, scope int) {
		t.Helper()
		turn := searchTurn{agent: agent, session: session, ownerID: owner, mode: chat.ModeResearch, content: question, note: ai.TurnNote(day, scope)}
		result, err := runResearchTurn(app, turn, context.Background(), &threadRecorder{app: app, turn: turn}, nil)
		if err != nil {
			t.Fatal(err)
		}
		persistResearchAnswer(app, turn, result, nil, nil)
	}
	day := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	ask("how much?", day, 12)
	ask("and since?", day.AddDate(0, 0, 1), 0)

	first, second := agent.threads[0], agent.threads[1]
	if note := first[1].Note; !strings.Contains(note, "12 selected documents") || !strings.Contains(note, "2026-12-31") {
		t.Fatalf("the first question went out with the note %q", note)
	}
	for i, sent := range first {
		if second[i].Content != sent.Content || second[i].Note != sent.Note {
			t.Fatalf("message %d was replayed as %+v, sent as %+v", i, second[i], sent)
		}
	}
	if note := second[len(second)-1].Note; !strings.Contains(note, "2027-01-01") || strings.Contains(note, "[Scope:") {
		t.Fatalf("the second question went out with the note %q", note)
	}
}

func TestAskedAtFollowsTheAskersTimeZone(t *testing.T) {
	if zone := askedAt("Asia/Tokyo").Location().String(); zone != "Asia/Tokyo" {
		t.Fatalf("zone = %q", zone)
	}
	for _, name := range []string{"", "Mars/Olympus", "../../etc/passwd"} {
		if got := askedAt(name); got.Location() != time.Local {
			t.Errorf("askedAt(%q) is in %v, want the server's zone", name, got.Location())
		}
	}
}
