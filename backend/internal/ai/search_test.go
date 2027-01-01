package ai

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Only the first stored hits become cards, so the documents the answer names
// go first, even one from an earlier turn or ranked past the cap.
func TestSearchPutsLinkedDocumentsFirst(t *testing.T) {
	t.Parallel()
	h, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "search_documents", args: `{"query":"Rezept"}`}}},
		scriptedTurn{content: "[Late](/document/d59), [Earlier](/document/prior1) and [Made up](/document/nope)."},
	)
	var found []DocumentHit
	for i := range 60 {
		found = append(found, DocumentHit{ID: "d" + strconv.Itoa(i), Title: "Doc"})
	}
	search := func(context.Context, SearchDocumentsArgs) ([]DocumentHit, error) { return found, nil }

	reply, hits, err := agent.Search(context.Background(), []ChatMessage{{Role: "user", Content: "Rezepte?"}}, nil, search,
		SearchOptions{PriorDocuments: []DocumentHit{{ID: "prior1", Title: "Earlier"}, {ID: "prior2", Title: "Not named"}}})
	if err != nil {
		t.Fatal(err)
	}
	if reply != "[Late](/document/d59), [Earlier](/document/prior1) and Made up." {
		t.Fatalf("reply = %q, want the real links kept and the invented one unwrapped", reply)
	}
	ids := make([]string, len(hits))
	for i, hit := range hits {
		ids[i] = hit.ID
	}
	if len(ids) != 61 || ids[0] != "d59" || ids[1] != "prior1" || ids[2] != "d0" || slices.Contains(ids, "prior2") {
		t.Fatalf("hits = %v", ids)
	}

	messages, _ := h.request(1)["messages"].([]any)
	last, _ := messages[len(messages)-1].(map[string]any)
	if content, _ := last["content"].(string); content != searchLinkRule {
		t.Fatalf("the answering turn does not repeat the link format: %v", last)
	}
}

func TestSearchTimeoutHasAFloor(t *testing.T) {
	for _, tc := range []struct {
		name string
		give time.Duration
		want time.Duration
	}{
		{"an extraction-sized timeout is raised", 2 * time.Minute, minSearchTimeout},
		{"unset gets the floor", 0, minSearchTimeout},
		{"a longer timeout is respected", 30 * time.Minute, 30 * time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := searchTimeout(tc.give); got != tc.want {
				t.Fatalf("timeout = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestFormatAvailableTagsPrompt(t *testing.T) {
	empty := formatAvailableTagsPrompt(nil)
	if !strings.Contains(empty, "none are defined") {
		t.Fatalf("expected empty-tags guidance, got %q", empty)
	}

	withTags := formatAvailableTagsPrompt([]string{" invoice ", "plumbing", "Invoice", ""})
	if !strings.Contains(withTags, "invoice") || !strings.Contains(withTags, "plumbing") {
		t.Fatalf("expected tag names in prompt, got %q", withTags)
	}
	if strings.Count(strings.ToLower(withTags), "invoice") != 1 {
		t.Fatalf("expected deduped invoice tag, got %q", withTags)
	}
	if !strings.Contains(withTags, "tags filter") {
		t.Fatalf("expected tags filter guidance, got %q", withTags)
	}
}

func TestBuildSearchSystemPromptIncludesTags(t *testing.T) {
	prompt := buildSearchSystemPrompt("en,de", "en", []string{"invoice", "tax"}, false)
	if !strings.Contains(prompt, "invoice") || !strings.Contains(prompt, "tax") {
		t.Fatalf("expected available tags in system prompt, got %q", prompt)
	}
	if !strings.Contains(prompt, "tags filter") {
		t.Fatalf("expected tags filter instruction, got %q", prompt)
	}
	if !strings.Contains(prompt, "en,de") {
		t.Fatalf("expected archive languages in system prompt, got %q", prompt)
	}
	// Search mode is two rounds; a question that needs more belongs in Research.
	if strings.Contains(strings.ToLower(prompt), "deep search mode") {
		t.Fatalf("search prompt still advertises deep mode: %q", prompt)
	}
	if !strings.Contains(prompt, "two rounds of tool calls") {
		t.Fatalf("expected the round limit, got %q", prompt)
	}
	if !strings.Contains(prompt, "Research mode") {
		t.Fatalf("expected a pointer to Research mode, got %q", prompt)
	}
}

func TestSearchDocumentsToolsDoesNotAdvertiseAResultCap(t *testing.T) {
	t.Parallel()
	tools := searchDocumentsTools()
	if len(tools) != 1 {
		t.Fatalf("tools = %d, want 1", len(tools))
	}
	props, _ := tools[0].GetFunction().Parameters["properties"].(map[string]any)
	if _, ok := props["limit"]; ok {
		t.Fatal("search_documents still advertises limit; models then cap themselves at 10-20")
	}
}

func TestFormatLanguagePromptFallsBackToResultLanguage(t *testing.T) {
	withList := formatLanguagePrompt("de,uk", "en", false)
	if !strings.Contains(withList, "de,uk") {
		t.Fatalf("expected the configured list, got %q", withList)
	}

	withoutList := formatLanguagePrompt("", "en", false)
	if !strings.Contains(withoutList, "en") {
		t.Fatalf("expected the result language as fallback, got %q", withoutList)
	}
	if strings.Contains(withoutList, "deep-search") {
		t.Fatalf("prompt still names the removed deep-search knob: %q", withoutList)
	}
}

func TestDecodeSearchArgsCoercesScalarKinds(t *testing.T) {
	// Models (and the DSML fallback) routinely emit the wrong JSON scalar kinds.
	args, err := decodeSearchArgs(`{"query": 2023, "tags": ["invoice", 7], "limit": "5"}`)
	if err != nil {
		t.Fatalf("decodeSearchArgs: %v", err)
	}
	if args.Query != "2023" {
		t.Fatalf("query = %q, want \"2023\"", args.Query)
	}
	if len(args.Tags) != 2 || args.Tags[0] != "invoice" || args.Tags[1] != "7" {
		t.Fatalf("tags = %v", args.Tags)
	}
	if args.Limit != 5 {
		t.Fatalf("limit = %d, want 5", args.Limit)
	}

	args, err = decodeSearchArgs(`{"query": "plain", "limit": 3}`)
	if err != nil || args.Query != "plain" || args.Limit != 3 {
		t.Fatalf("well-formed args mishandled: %+v err=%v", args, err)
	}

	if _, err := decodeSearchArgs(`not json`); err == nil {
		t.Fatal("expected error for non-JSON arguments")
	}
}

func TestFormatLanguagePromptWithDenseRetrievalStopsPerLanguageSearches(t *testing.T) {
	dense := formatLanguagePrompt("de,uk", "en", true)
	if !strings.Contains(dense, "Do not repeat a search translated into another language") {
		t.Fatalf("dense prompt still invites per-language searches: %q", dense)
	}
	if strings.Contains(dense, "once per language") {
		t.Fatalf("dense prompt kept the keyword-only instruction: %q", dense)
	}
	if !strings.Contains(dense, "de,uk") {
		t.Fatalf("dense prompt should still name the archive languages for exact terms: %q", dense)
	}

	keyword := formatLanguagePrompt("de,uk", "en", false)
	if !strings.Contains(keyword, "once per language") {
		t.Fatalf("keyword-only prompt lost the per-language instruction: %q", keyword)
	}
}

// Ask AI has one round of tools, so a count it could have run must not come
// back as an error, and one it could not has to say what would have worked.
func TestSearchCountsWhateverCaseTheGroupingIsIn(t *testing.T) {
	t.Parallel()
	for args, want := range map[string]string{
		`{"group_by":" Year "}`: `"count":7`,
		`{"group_by":"colour"}`: "document_type, correspondent",
	} {
		h, agent := newResearchAgent(t,
			scriptedTurn{toolCalls: []scriptedToolCall{{name: "count_documents", args: args}}},
			scriptedTurn{content: "Seven."},
		)
		_, _, err := agent.Search(context.Background(), []ChatMessage{{Role: "user", Content: "how many a year?"}}, nil,
			func(context.Context, SearchDocumentsArgs) ([]DocumentHit, error) { return nil, nil },
			SearchOptions{Count: func(_ context.Context, args CountArgs) (CountResult, error) {
				if args.GroupBy != "year" {
					t.Errorf("group_by reached the counter as %q", args.GroupBy)
				}
				return CountResult{Count: 7, GroupBy: args.GroupBy}, nil
			}})
		if err != nil {
			t.Fatal(err)
		}
		content := toolMessageContent(t, h.request(1), "count_documents")
		if !strings.Contains(content, want) || !json.Valid([]byte(content)) {
			t.Fatalf("%s answered %s, want JSON with %s", args, content, want)
		}
	}
}

func TestSearchLooksOnceMoreAndThenAnswers(t *testing.T) {
	t.Parallel()
	h, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "search_documents", args: `{"query":"vacation"}`}}},
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "search_documents", args: `{"query":"Jahresurlaub"}`}}},
		scriptedTurn{content: "30 days: [Contract](/document/contract)."},
	)
	reply, hits, err := agent.Search(context.Background(), []ChatMessage{{Role: "user", Content: "how many vacation days?"}}, nil,
		func(_ context.Context, args SearchDocumentsArgs) ([]DocumentHit, error) {
			if args.Query == "vacation" {
				return hitsFor("other"), nil
			}
			return hitsFor("contract"), nil
		}, SearchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(reply, "30 days") || len(hits) != 2 || hits[0].ID != "contract" {
		t.Fatalf("reply = %q, hits = %+v", reply, hits)
	}
	for i, want := range []string{"auto", "auto", "none"} {
		if got := h.request(i)["tool_choice"]; got != want {
			t.Errorf("request %d has tool_choice %v, want %s", i, got, want)
		}
	}
}

func TestLeakedToolMarkupIsNeverTheReply(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"search_documents", "count_documents", "read_documents"} {
		leaked := `<tool_calls><invoke name="` + name + `">{"query":"rent"}</invoke></tool_calls>`
		if reply := finalizeSearchReply(leaked, hitsFor("doc1")); strings.Contains(reply, name) || !strings.Contains(reply, "Doc doc1") {
			t.Errorf("%s: reply = %q, want the hits listed instead", name, reply)
		}
	}
	if reply := finalizeSearchReply("You have 7 invoices.", nil); reply != "You have 7 invoices." {
		t.Errorf("a plain answer was replaced: %q", reply)
	}
}
