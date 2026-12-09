package chat_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"

	"lemmary/backend/internal/ai"
	"lemmary/backend/internal/chat"
)

func TestParseKind(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want chat.Kind
		ok   bool
	}{
		{"search", chat.KindSearch, true},
		{"document", chat.KindDocument, true},
		{"  Search  ", chat.KindSearch, true},
		{"", "", false},
		{"other", "", false},
	} {
		got, ok := chat.ParseKind(tc.raw)
		if ok != tc.ok || got != tc.want {
			t.Errorf("ParseKind(%q) = %q,%v want %q,%v", tc.raw, got, ok, tc.want, tc.ok)
		}
	}
}

func TestDeriveTitleCollapsesWhitespace(t *testing.T) {
	got := chat.DeriveTitle("  find the\n\tplumbing   invoice  ")
	if got != "find the plumbing invoice" {
		t.Fatalf("got %q", got)
	}
}

func TestDeriveTitleShowsAttachedDocumentsAsMentions(t *testing.T) {
	got := chat.DeriveTitle("what does [My lease](/document/abc123) say about pets")
	if got != "what does @My lease say about pets" {
		t.Fatalf("got %q", got)
	}
}

func TestDeriveTitleTruncates(t *testing.T) {
	got := chat.DeriveTitle(strings.Repeat("a", 200))
	if utf8.RuneCountInString(got) != chat.MaxTitleRunes+1 {
		t.Fatalf("expected %d runes plus an ellipsis, got %d: %q", chat.MaxTitleRunes, utf8.RuneCountInString(got), got)
	}
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("expected an ellipsis, got %q", got)
	}
}

// A multi-byte title must be cut on a rune boundary, not a byte one.
func TestDeriveTitleMultiByte(t *testing.T) {
	got := chat.DeriveTitle(strings.Repeat("щ", 200))
	if !utf8.ValidString(got) {
		t.Fatalf("invalid UTF-8: %q", got)
	}
	if utf8.RuneCountInString(got) != chat.MaxTitleRunes+1 {
		t.Fatalf("got %d runes: %q", utf8.RuneCountInString(got), got)
	}
}

func TestDeriveTitleBlankFallsBack(t *testing.T) {
	for _, raw := range []string{"", "   ", "\n\t "} {
		if got := chat.DeriveTitle(raw); got != chat.UntitledSession {
			t.Errorf("DeriveTitle(%q) = %q want %q", raw, got, chat.UntitledSession)
		}
	}
}

func TestNormalizeTitle(t *testing.T) {
	if got := chat.NormalizeTitle("  Tax   2024 "); got != "Tax 2024" {
		t.Fatalf("got %q", got)
	}
	if got := chat.NormalizeTitle("   "); got != chat.UntitledSession {
		t.Fatalf("blank rename should fall back, got %q", got)
	}
}

// The marks stack rather than the prefix nesting, so a fork of a fork says how
// far it is from the original in one glance.
func TestForkTitleStacksItsMarks(t *testing.T) {
	first := chat.ForkTitle("Tax 2024")
	if first != "⑂ Tax 2024" {
		t.Fatalf("ForkTitle() = %q", first)
	}
	second := chat.ForkTitle(first)
	if second != "⑂⑂ Tax 2024" {
		t.Fatalf("ForkTitle(fork) = %q", second)
	}
	if third := chat.ForkTitle(second); third != "⑂⑂⑂ Tax 2024" {
		t.Fatalf("ForkTitle(fork of fork) = %q", third)
	}
}

func TestForkTitleBlankFallsBack(t *testing.T) {
	if got := chat.ForkTitle("   "); got != "⑂ "+chat.UntitledSession {
		t.Fatalf("ForkTitle(blank) = %q", got)
	}
}

// A title already at the column width must not be pushed past it by the mark.
func TestForkTitleFitsTheColumn(t *testing.T) {
	long := chat.ForkTitle(strings.Repeat("d", chat.MaxTitleColumnRunes))
	if n := utf8.RuneCountInString(long); n > chat.MaxTitleColumnRunes {
		t.Fatalf("forked title exceeded the column: %d runes", n)
	}
	if !strings.HasPrefix(long, chat.ForkMark) {
		t.Fatalf("truncation ate the mark: %q", long)
	}
}

// The ellipsis TruncateRunes appends is part of the result, so a value cut to
// exactly the column width would be one rune too long to save.
func TestFitColumnLeavesRoomForTheEllipsis(t *testing.T) {
	for _, max := range []int{1, 2, 10, chat.MaxTitleColumnRunes, chat.MaxMessageRunes} {
		got := chat.FitColumn(strings.Repeat("b", max*2), max)
		if n := utf8.RuneCountInString(got); n > max {
			t.Errorf("FitColumn(_, %d) returned %d runes", max, n)
		}
	}
}

func TestNormalizeTitleFitsTheColumn(t *testing.T) {
	long := chat.NormalizeTitle(strings.Repeat("b", 500))
	if n := utf8.RuneCountInString(long); n > chat.MaxTitleColumnRunes {
		t.Fatalf("rename exceeded the column: %d runes", n)
	}
}

// A derived title is cut to the display length, not the column width.
func TestDeriveTitleFitsTheColumn(t *testing.T) {
	long := chat.DeriveTitle(strings.Repeat("c", 500))
	if n := utf8.RuneCountInString(long); n > chat.MaxTitleColumnRunes {
		t.Fatalf("derived title exceeded the column: %d runes", n)
	}
}

func hit(id string) ai.DocumentHit {
	return ai.DocumentHit{ID: id, Title: "Invoice " + id, OCRSnippet: strings.Repeat("s", 400), Summary: strings.Repeat("u", 400)}
}

func hitsRecord(t *testing.T, value any) *core.Record {
	t.Helper()
	collection := core.NewBaseCollection(chat.MessagesCollection)
	collection.Fields.Add(&core.JSONField{Name: "documents", MaxSize: chat.MaxHitsJSONBytes})
	record := core.NewRecord(collection)
	record.Set("documents", value)
	return record
}

func TestEncodeDecodeHitsRoundTrip(t *testing.T) {
	hits := []ai.DocumentHit{hit("a"), hit("b")}
	encoded := chat.EncodeHits(hits)
	if encoded == nil {
		t.Fatal("expected an encoded payload")
	}
	got := chat.DecodeHits(hitsRecord(t, encoded))
	if len(got) != 2 || got[0].ID != "a" || got[1].Title != "Invoice b" {
		t.Fatalf("round trip lost data: %+v", got)
	}
}

// Field values would only crowd the snapshot's budget: no card shows them.
func TestEncodeHitsLeavesFieldsOut(t *testing.T) {
	withFields := hit("a")
	withFields.Fields = map[string]any{"Note": strings.Repeat("n", 500)}
	hits := []ai.DocumentHit{withFields}
	got := chat.DecodeHits(hitsRecord(t, chat.EncodeHits(hits)))
	if len(got) != 1 || got[0].Fields != nil || got[0].OCRSnippet == "" {
		t.Fatalf("stored hit = %+v", got)
	}
	if hits[0].Fields == nil {
		t.Fatal("encoding cleared the caller's fields")
	}
}

func TestEncodeHitsEmpty(t *testing.T) {
	if chat.EncodeHits(nil) != nil {
		t.Fatal("no hits should encode to nothing")
	}
}

func TestEncodeDecodeStepsRoundTrip(t *testing.T) {
	steps := []chat.StoredStep{
		{Kind: "search", Status: "done", Query: "plumbing", Count: 2},
		{Kind: "read", Status: "done", Titles: []string{"Invoice"}, Distilled: true},
	}
	encoded := chat.EncodeSteps(steps)
	if encoded == nil {
		t.Fatal("expected an encoded payload")
	}
	collection := core.NewBaseCollection(chat.MessagesCollection)
	collection.Fields.Add(&core.JSONField{Name: "steps", MaxSize: chat.MaxStepsJSONBytes})
	record := core.NewRecord(collection)
	record.Set("steps", encoded)
	got := chat.DecodeSteps(record)
	if len(got) != 2 || got[0].Query != "plumbing" || !got[1].Distilled {
		t.Fatalf("round trip lost data: %+v", got)
	}
}

func TestEncodeStepsEmpty(t *testing.T) {
	if chat.EncodeSteps(nil) != nil {
		t.Fatal("no steps should encode to nothing")
	}
}

func TestStepFromEventCopiesTrailFields(t *testing.T) {
	got := chat.StepFromEvent(ai.ResearchEvent{
		Type:      "step",
		Kind:      "read",
		Status:    "done",
		Titles:    []string{"Invoice"},
		Distilled: true,
	})
	if got.Kind != "read" || got.Status != "done" || !got.Distilled || len(got.Titles) != 1 {
		t.Fatalf("StepFromEvent = %+v", got)
	}
	if got := chat.StepFromEvent(ai.ResearchEvent{Kind: "count", GroupBy: "year"}); got.GroupBy != "year" {
		t.Fatalf("StepFromEvent dropped the grouping: %+v", got)
	}
}

func TestEncodeHitsCapsCount(t *testing.T) {
	hits := make([]ai.DocumentHit, 0, chat.MaxHitsPerTurn+20)
	for i := range chat.MaxHitsPerTurn + 20 {
		hits = append(hits, ai.DocumentHit{ID: string(rune('a' + i%26)), Title: "t"})
	}
	var decoded []ai.DocumentHit
	if err := json.Unmarshal([]byte(chat.EncodeHits(hits)), &decoded); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(decoded) > chat.MaxHitsPerTurn {
		t.Fatalf("got %d hits, want at most %d", len(decoded), chat.MaxHitsPerTurn)
	}
}

// Over budget, the long free-text fields go before any hit does.
func TestEncodeHitsShedsSnippetsBeforeHits(t *testing.T) {
	hits := make([]ai.DocumentHit, 0, chat.MaxHitsPerTurn)
	for i := range chat.MaxHitsPerTurn {
		hits = append(hits, ai.DocumentHit{
			ID:         string(rune('a' + i%26)),
			Title:      "Invoice",
			OCRSnippet: strings.Repeat("s", 3000),
			Summary:    strings.Repeat("u", 3000),
		})
	}
	encoded := chat.EncodeHits(hits)
	if len(encoded) > chat.MaxHitsJSONBytes {
		t.Fatalf("payload is %d bytes, over the %d cap", len(encoded), chat.MaxHitsJSONBytes)
	}
	var decoded []ai.DocumentHit
	if err := json.Unmarshal([]byte(encoded), &decoded); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(decoded) != chat.MaxHitsPerTurn {
		t.Fatalf("hits were dropped before snippets: kept %d of %d", len(decoded), chat.MaxHitsPerTurn)
	}
	if decoded[0].OCRSnippet != "" || decoded[0].Summary != "" {
		t.Fatal("expected snippets and summaries to be shed")
	}
}

// PocketBase hands a JSON field back as a raw string after a fresh read and as
// a typed value after a save.
func TestDecodeHitsHandlesBothRecordShapes(t *testing.T) {
	raw, err := json.Marshal([]ai.DocumentHit{{ID: "x", Title: "X"}})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	for name, value := range map[string]any{
		"raw string": string(raw),
		"json raw":   types.JSONRaw(raw),
	} {
		got := chat.DecodeHits(hitsRecord(t, value))
		if len(got) != 1 || got[0].ID != "x" {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}

func TestDecodeHitsEmptyRecord(t *testing.T) {
	if got := chat.DecodeHits(hitsRecord(t, nil)); got != nil {
		t.Fatalf("expected nil, got %+v", got)
	}
}

// A derived title has to fit the column a rename also writes to.
func TestLimitsAreConsistent(t *testing.T) {
	if chat.MaxTitleRunes >= chat.MaxTitleColumnRunes {
		t.Fatalf("MaxTitleRunes (%d) must fit inside MaxTitleColumnRunes (%d)",
			chat.MaxTitleRunes, chat.MaxTitleColumnRunes)
	}
}

func messageRecord(t *testing.T, role string, hits []ai.DocumentHit) *core.Record {
	t.Helper()
	collection := core.NewBaseCollection(chat.MessagesCollection)
	collection.Fields.Add(
		&core.TextField{Name: "role"},
		&core.JSONField{Name: "documents", MaxSize: chat.MaxHitsJSONBytes},
	)
	record := core.NewRecord(collection)
	record.Set("role", role)
	if encoded := chat.EncodeHits(hits); encoded != nil {
		record.Set("documents", encoded)
	}
	return record
}

func TestPriorHitsDedupesAndCaps(t *testing.T) {
	records := []*core.Record{
		messageRecord(t, chat.RoleUser, nil),
		messageRecord(t, chat.RoleAssistant, []ai.DocumentHit{
			{ID: "a", Title: "Old title", Passages: []ai.Passage{{Text: "old passage"}}},
			{ID: "b", Title: "B"},
		}),
		messageRecord(t, chat.RoleUser, nil),
		messageRecord(t, chat.RoleAssistant, []ai.DocumentHit{
			{ID: "a", Title: "New title"},
			{ID: "c", Title: "C"},
		}),
	}

	got := chat.PriorHitsFrom(records)
	if len(got) != 3 {
		t.Fatalf("got %d hits, want 3 deduped: %+v", len(got), got)
	}
	// Newest turn first, and the newest version of a repeated document wins.
	if got[0].ID != "a" || got[0].Title != "New title" {
		t.Fatalf("latest-wins failed: %+v", got[0])
	}
	if got[1].ID != "c" || got[2].ID != "b" {
		t.Fatalf("order = %s,%s,%s; want the newest turn's documents first", got[0].ID, got[1].ID, got[2].ID)
	}
	for _, hit := range got {
		if len(hit.Passages) != 0 {
			t.Fatalf("passages chosen for an earlier question were carried forward: %+v", hit)
		}
	}

	// The user's own turns carry no documents, and are not consulted for them.
	if hits := chat.PriorHitsFrom([]*core.Record{messageRecord(t, chat.RoleUser, []ai.DocumentHit{{ID: "x"}})}); len(hits) != 0 {
		t.Fatalf("documents were read off a user turn: %+v", hits)
	}

	// The cap holds, and it keeps the newest evidence.
	many := make([]*core.Record, 0, 4)
	for turn := range 4 {
		hits := make([]ai.DocumentHit, 0, 40)
		for i := range 40 {
			hits = append(hits, ai.DocumentHit{ID: fmt.Sprintf("t%d-%d", turn, i), Title: "T"})
		}
		many = append(many, messageRecord(t, chat.RoleAssistant, hits))
	}
	capped := chat.PriorHitsFrom(many)
	if len(capped) != chat.MaxPriorHits {
		t.Fatalf("got %d hits, want the %d cap", len(capped), chat.MaxPriorHits)
	}
	if !strings.HasPrefix(capped[0].ID, "t3-") {
		t.Fatalf("the cap kept the oldest evidence: %s", capped[0].ID)
	}
}

// Passages are the largest field on a hit and the snippet already carries the
// best of them, so they are the first thing given up.
func TestEncodeHitsShedsPassagesFirst(t *testing.T) {
	hits := make([]ai.DocumentHit, 0, 20)
	for i := range 20 {
		hits = append(hits, ai.DocumentHit{
			ID:         fmt.Sprintf("d%d", i),
			Title:      "Invoice",
			OCRSnippet: strings.Repeat("s", 200),
			Summary:    strings.Repeat("u", 200),
			Passages: []ai.Passage{
				{Text: strings.Repeat("p", 2000)},
				{Text: strings.Repeat("q", 2000)},
			},
		})
	}
	encoded := chat.EncodeHits(hits)
	if len(encoded) > chat.MaxHitsJSONBytes {
		t.Fatalf("payload is %d bytes, over the %d cap", len(encoded), chat.MaxHitsJSONBytes)
	}
	var decoded []ai.DocumentHit
	if err := json.Unmarshal([]byte(encoded), &decoded); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(decoded) != 20 {
		t.Fatalf("hits were dropped before passages: kept %d of 20", len(decoded))
	}
	if len(decoded[0].Passages) != 0 {
		t.Fatal("expected passages to be shed first")
	}
	if decoded[0].OCRSnippet == "" || decoded[0].Summary == "" {
		t.Fatal("the card's own fields were shed alongside the passages")
	}
}
