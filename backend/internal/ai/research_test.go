package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/openai/openai-go/v3/shared"
)

// scriptedTurn is one canned model response: either tool calls, or the prose
// the answer phase streams back.
type scriptedTurn struct {
	toolCalls []scriptedToolCall
	content   string
	// cutOff drops the connection part-way through the streamed answer, the way
	// a request timeout does once the model has already started talking.
	cutOff bool
	// httpStatus, when set, is returned instead of a completion - the way a
	// provider refuses a request that has outgrown the model's context window.
	httpStatus int
	// promptTokens, when set, is reported as this turn's prompt usage. Zero
	// leaves the usage object out entirely, the way a provider that counts
	// nothing answers.
	promptTokens int
}

type scriptedToolCall struct {
	name string
	args string
}

// researchHarness replays turns in order and records what the agent sent.
type researchHarness struct {
	mu       sync.Mutex
	turns    []scriptedTurn
	next     int
	requests []map[string]any
}

func (h *researchHarness) handler(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)

	h.mu.Lock()
	h.requests = append(h.requests, body)
	turn := scriptedTurn{content: "No further information."}
	if h.next < len(h.turns) {
		turn = h.turns[h.next]
		h.next++
	}
	h.mu.Unlock()

	if stream, _ := body["stream"].(bool); stream {
		writeChatStream(w, turn.content, turn.cutOff)
		return
	}
	if turn.httpStatus != 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(turn.httpStatus)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{
				"message": "This model's maximum context length has been exceeded.",
				"type":    "invalid_request_error",
				"code":    "context_length_exceeded",
			},
		})
		return
	}
	writeToolCallJSON(w, turn)
}

func (h *researchHarness) requestCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.requests)
}

func (h *researchHarness) request(i int) map[string]any {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.requests[i]
}

func writeToolCallJSON(w http.ResponseWriter, turn scriptedTurn) {
	message := map[string]any{"role": "assistant", "content": turn.content}
	if len(turn.toolCalls) > 0 {
		calls := make([]map[string]any, 0, len(turn.toolCalls))
		for i, call := range turn.toolCalls {
			calls = append(calls, map[string]any{
				"id":       fmt.Sprintf("call_%d", i),
				"type":     "function",
				"function": map[string]any{"name": call.name, "arguments": call.args},
			})
		}
		message["tool_calls"] = calls
	}
	w.Header().Set("Content-Type", "application/json")
	body := map[string]any{
		"id":      "chatcmpl-test",
		"object":  "chat.completion",
		"created": 1,
		"model":   "test",
		"choices": []map[string]any{{"index": 0, "message": message, "finish_reason": "stop"}},
	}
	if turn.promptTokens > 0 {
		body["usage"] = map[string]any{
			"prompt_tokens":     turn.promptTokens,
			"completion_tokens": 10,
			"total_tokens":      turn.promptTokens + 10,
		}
	}
	_ = json.NewEncoder(w).Encode(body)
}

// writeChatStream emits the answer as SSE chunks, one word at a time. cutOff
// stops half way and drops the connection, which is what a timeout
// mid-generation looks like to the client.
func writeChatStream(w http.ResponseWriter, content string, cutOff bool) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	words := strings.SplitAfter(content, " ")
	for i, word := range words {
		if word == "" {
			continue
		}
		if cutOff && i >= len(words)/2 {
			// Abort without the terminating frame: the client sees a broken
			// stream, with everything before this already delivered.
			panic(http.ErrAbortHandler)
		}
		chunk := map[string]any{
			"id":      "chatcmpl-test",
			"object":  "chat.completion.chunk",
			"created": 1,
			"model":   "test",
			"choices": []map[string]any{{"index": i, "delta": map[string]any{"content": word}}},
		}
		encoded, _ := json.Marshal(chunk)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", encoded)
		if flusher != nil {
			flusher.Flush()
		}
	}
	_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	if flusher != nil {
		flusher.Flush()
	}
}

func newResearchAgent(t *testing.T, turns ...scriptedTurn) (*researchHarness, SearchAgent) {
	t.Helper()
	h := &researchHarness{turns: turns}
	srv := httptest.NewServer(http.HandlerFunc(h.handler))
	t.Cleanup(srv.Close)
	agent := NewSearchAgent("openai", "test-key", "mistral-small-latest", srv.URL, 5*time.Second, "en,de", "en", slog.Default())
	return h, agent
}

func hitsFor(ids ...string) []DocumentHit {
	hits := make([]DocumentHit, 0, len(ids))
	for _, id := range ids {
		hits = append(hits, DocumentHit{ID: id, Title: "Doc " + id, OCRSnippet: "…snippet…"})
	}
	return hits
}

// The model is told the day and the scope on the question it is sent, while the
// tools' default focus keeps the question as asked. A later turn sends the same
// bytes again, or the provider's cached prefix ends at the first question.
func TestResearchSendsTheNoteWithTheQuestionOnEveryTurn(t *testing.T) {
	t.Parallel()
	h, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "read_documents", args: `{"ids":["doc1"]}`}}},
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "See [Doc doc1](/document/doc1)."},
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "Yes."},
	)
	asked := time.Date(2027, 1, 1, 0, 30, 0, 0, time.FixedZone("CET", 3600))
	thread := []ThreadMessage{
		{Role: "system", Content: "you are researching the archive"},
		{Role: "user", Content: "how much did I pay?", Note: TurnNote(asked, 12)},
	}
	var focus string
	ask := func() {
		t.Helper()
		result, err := agent.Research(context.Background(), ResearchRequest{
			Thread:         thread,
			PriorDocuments: hitsFor("doc1"),
			Record:         func(m ThreadMessage) { thread = append(thread, m) },
			Search:         func(context.Context, SearchDocumentsArgs) ([]DocumentHit, error) { return nil, nil },
			Read: func(_ context.Context, req ReadRequest) ([]DocumentContent, error) {
				focus = req.Question
				return []DocumentContent{{ID: "doc1", Title: "Doc doc1", Text: "Premium 200 EUR"}}, nil
			},
		}, nil)
		if err != nil {
			t.Fatalf("Research: %v", err)
		}
		thread = append(thread, ThreadMessage{Role: "assistant", Content: result.Reply})
	}
	ask()
	thread = append(thread, ThreadMessage{Role: "user", Content: "and this year?", Note: TurnNote(asked.AddDate(0, 0, 1), 0)})
	ask()

	question := func(request int) string {
		messages, _ := h.request(request)["messages"].([]any)
		message, _ := messages[1].(map[string]any)
		content, _ := message["content"].(string)
		return content
	}
	first := question(0)
	if !strings.Contains(first, "limited this question to 12 selected documents") || !strings.Contains(first, "Today is Friday, 2027-01-01") {
		t.Fatalf("the question sent does not carry its scope and day: %q", first)
	}
	if replayed := question(3); replayed != first {
		t.Fatalf("the next turn replayed the question as %q, want %q", replayed, first)
	}
	if focus != "how much did I pay?" {
		t.Fatalf("read focus = %q, want the question as asked", focus)
	}
	if note := TurnNote(asked, 0); strings.Contains(note, "[Scope:") {
		t.Fatalf("an unscoped turn says it is scoped: %q", note)
	}
}

func TestResearchSearchesThenReadsThenAnswers(t *testing.T) {
	t.Parallel()
	h, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "search_documents", args: `{"query":"car insurance"}`}}},
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "read_documents", args: `{"ids":["doc1","doc2"]}`}}},
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "You paid 200 EUR, see [Doc doc1](/document/doc1)."},
	)

	var readIDs []string
	var events []ResearchEvent
	result, err := agent.Research(context.Background(), ResearchRequest{
		Thread: []ThreadMessage{{Role: "user", Content: "how much did I pay?"}},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			return hitsFor("doc1", "doc2"), nil
		},
		Read: func(_ context.Context, req ReadRequest) ([]DocumentContent, error) {
			readIDs = req.IDs
			return []DocumentContent{
				{ID: "doc1", Title: "Doc doc1", Text: "Premium 200 EUR"},
				{ID: "doc2", Title: "Doc doc2", Text: "Premium 0 EUR"},
			}, nil
		},
	}, func(e ResearchEvent) { events = append(events, e) })
	if err != nil {
		t.Fatalf("Research: %v", err)
	}

	if len(readIDs) != 2 || readIDs[0] != "doc1" || readIDs[1] != "doc2" {
		t.Fatalf("read ids = %v", readIDs)
	}
	if !strings.Contains(result.Reply, "/document/doc1") {
		t.Fatalf("reply lost its citation: %q", result.Reply)
	}
	if len(result.Documents) != 2 {
		t.Fatalf("documents = %d, want 2", len(result.Documents))
	}

	// Search, read, and answer each report a start and a done.
	var kinds []string
	for _, e := range events {
		if e.Type == "step" {
			kinds = append(kinds, e.Kind+":"+e.Status)
		}
	}
	want := []string{"search:start", "search:done", "read:start", "read:done", "answer:start", "answer:done"}
	if strings.Join(kinds, ",") != strings.Join(want, ",") {
		t.Fatalf("steps = %v, want %v", kinds, want)
	}

	// The answer streamed with the tools refused rather than removed: the model
	// cannot emit tool markup into visible prose, and the prefix the rounds
	// before it cached still matches, tool list included.
	var streamed strings.Builder
	for _, e := range events {
		if e.Type == "delta" {
			streamed.WriteString(e.Content)
		}
	}
	if !strings.Contains(streamed.String(), "200 EUR") {
		t.Fatalf("answer did not stream, got %q", streamed.String())
	}
	last := h.request(h.requestCount() - 1)
	if !hasTools(last) {
		t.Fatalf("answer phase dropped the tools, breaking the cached prefix: %v", last)
	}
	if choice, _ := last["tool_choice"].(string); choice != "none" {
		t.Fatalf("answer phase tool_choice = %q, want none", choice)
	}
	if stream, _ := last["stream"].(bool); !stream {
		t.Fatalf("answer phase was not streamed: %v", last)
	}
}

func TestResearchIsNotCappedAtFourRounds(t *testing.T) {
	t.Parallel()
	// A research run that keeps finding new documents must not stop early.
	turns := make([]scriptedTurn, 0, 9)
	for i := range 8 {
		turns = append(turns, scriptedTurn{toolCalls: []scriptedToolCall{
			{name: "search_documents", args: fmt.Sprintf(`{"query":"term %d"}`, i)},
		}})
	}
	turns = append(turns, scriptedTurn{content: "done"})
	_, agent := newResearchAgent(t, turns...)

	searches := 0
	result, err := agent.Research(context.Background(), ResearchRequest{
		Thread: []ThreadMessage{{Role: "user", Content: "summarise everything"}},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			searches++
			return hitsFor(fmt.Sprintf("doc%d", searches)), nil
		},
		Read: func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) {
			return nil, nil
		},
	}, nil)
	if err != nil {
		t.Fatalf("Research: %v", err)
	}
	if searches != 8 {
		t.Fatalf("searches = %d, want 8 — the run was cut short", searches)
	}
	if len(result.Documents) != 8 {
		t.Fatalf("documents = %d, want 8", len(result.Documents))
	}
}

func TestResearchReturnsAProviderContextError(t *testing.T) {
	t.Parallel()
	// A run that outgrows the model is the provider's to refuse: the error
	// surfaces rather than a synthesized answer.
	_, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "search_documents", args: `{"query":"everything"}`}}},
		scriptedTurn{httpStatus: http.StatusBadRequest},
	)

	searches := 0
	_, err := agent.Research(context.Background(), ResearchRequest{
		Thread: []ThreadMessage{{Role: "user", Content: "summarise everything"}},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			searches++
			return hitsFor("doc1"), nil
		},
		Read: func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) {
			return nil, nil
		},
	}, nil)
	if err == nil {
		t.Fatal("expected the provider's context-length error")
	}
	if searches != 1 {
		t.Fatalf("searches = %d, want 1 before the provider refused", searches)
	}
	if !strings.Contains(strings.ToLower(err.Error()), "context") && !strings.Contains(err.Error(), "400") {
		t.Fatalf("error should name the provider refusal, got %v", err)
	}
}

// The point of storing a thread: the next turn inherits the last one's work
// rather than paying for it again. Everything stored is sent, in order, and the
// run appends only what it adds.
func TestResearchReplaysTheStoredThreadAndRecordsWhatItAdds(t *testing.T) {
	t.Parallel()
	h, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "read_documents", args: `{"ids":["doc1"]}`}}},
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "Still 200 EUR."},
	)

	// What an earlier turn left behind.
	stored := []ThreadMessage{
		{Role: "system", Content: "you are researching the archive"},
		{Role: "user", Content: "how much did I pay?"},
		{Role: "assistant", Calls: []ToolCall{{ID: "call_0", Name: "search_documents", Arguments: `{"query":"insurance"}`}}},
		{Role: "tool", Content: `{"documents":[{"id":"doc1"}]}`, CallID: "call_0"},
		{Role: "assistant", Content: "You paid 200 EUR."},
		{Role: "user", Content: "and with the discount?"},
	}

	var recorded []ThreadMessage
	_, err := agent.Research(context.Background(), ResearchRequest{
		Thread: stored,
		Record: func(msg ThreadMessage) { recorded = append(recorded, msg) },
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) { return nil, nil },
		Read: func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) {
			return []DocumentContent{{ID: "doc1", Title: "Doc doc1", Text: "Premium 200 EUR"}}, nil
		},
		PriorDocuments: hitsFor("doc1"),
	}, nil)
	if err != nil {
		t.Fatalf("Research: %v", err)
	}

	sent, _ := h.request(0)["messages"].([]any)
	if len(sent) < len(stored) {
		t.Fatalf("first request carried %d messages, want at least the %d stored", len(sent), len(stored))
	}
	for i, want := range stored {
		got, _ := sent[i].(map[string]any)
		if got["role"] != want.Role {
			t.Fatalf("message %d role = %v, want %q -- the stored thread was not replayed in order", i, got["role"], want.Role)
		}
	}
	// The tool result of the earlier turn is in the prompt, which is what saves
	// this turn from reading the document again.
	if !strings.Contains(fmt.Sprint(sent), `{"documents":[{"id":"doc1"}]}`) {
		t.Fatalf("the earlier turn's tool result was not replayed: %v", sent)
	}
	// And the system prompt was not rebuilt over the stored one, or every turn
	// would move the prefix the provider caches.
	if first, _ := sent[0].(map[string]any); first["content"] != "you are researching the archive" {
		t.Fatalf("stored system prompt was replaced: %v", first)
	}

	// Recorded: this turn's call and its result, and nothing that was already
	// stored. The answer is not here -- it comes back in the result, with the
	// documents and usage that belong to it.
	var roles []string
	for _, msg := range recorded {
		roles = append(roles, msg.Role)
	}
	if strings.Join(roles, ",") != "assistant,tool" {
		t.Fatalf("recorded = %v, want this turn's call and its result", roles)
	}
	if len(recorded[0].Calls) != 1 || recorded[0].Calls[0].Name != "read_documents" {
		t.Fatalf("the recorded call is not the one that was made: %+v", recorded[0])
	}
	if recorded[1].CallID != recorded[0].Calls[0].ID {
		t.Fatalf("the recorded result does not answer the recorded call: %+v", recorded)
	}
}

// A new conversation is opened with the prompt the caller asks for and stores,
// so that every later turn replays that one rather than a freshly built one.
// A thread that arrives without it is still run: the prompt is prepended for
// the call and nothing is recorded, which is what the one-shot callers need.
func TestResearchOpensOnTheCallersSystemPrompt(t *testing.T) {
	t.Parallel()
	h, agent := newResearchAgent(t,
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "An answer."},
	)

	if prompt := agent.SystemPrompt(ResearchRequest{}); !strings.Contains(prompt, "search_documents") {
		t.Fatalf("SystemPrompt is not the research one: %q", prompt)
	}

	var recorded []ThreadMessage
	_, err := agent.Research(context.Background(), ResearchRequest{
		Thread: []ThreadMessage{{Role: "user", Content: "how much did I pay?"}},
		Record: func(msg ThreadMessage) { recorded = append(recorded, msg) },
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) { return nil, nil },
		Read:   func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) { return nil, nil },
	}, nil)
	if err != nil {
		t.Fatalf("Research: %v", err)
	}
	for _, msg := range recorded {
		if msg.Role == "system" {
			t.Fatalf("the run recorded a system row the caller had not stored: %+v", recorded)
		}
	}
	sent, _ := h.request(0)["messages"].([]any)
	if first, _ := sent[0].(map[string]any); first["role"] != "system" {
		t.Fatalf("the request opened on %v, want a system message", first["role"])
	}
}

// Resuming: a thread that stops on a tool result is a turn whose run died. The
// loop picks it up rather than asking for a new question.
func TestResearchResumesAThreadThatEndsOnAToolResult(t *testing.T) {
	t.Parallel()
	_, agent := newResearchAgent(t,
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "EUR 412, from the invoice."},
	)

	result, err := agent.Research(context.Background(), ResearchRequest{
		Thread: []ThreadMessage{
			{Role: "system", Content: "you are researching the archive"},
			{Role: "user", Content: "how much did I pay?"},
			{Role: "assistant", Calls: []ToolCall{{ID: "call_0", Name: "search_documents", Arguments: `{"query":"invoice"}`}}},
			{Role: "tool", Content: `{"documents":[{"id":"doc1"}]}`, CallID: "call_0"},
		},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) { return nil, nil },
		Read:   func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) { return nil, nil },
	}, nil)
	if err != nil {
		t.Fatalf("Research: %v", err)
	}
	if !strings.Contains(result.Reply, "412") {
		t.Fatalf("resumed run did not answer the stored question: %q", result.Reply)
	}
}

func usageEvents(events []ResearchEvent) []ResearchEvent {
	var out []ResearchEvent
	for _, e := range events {
		if e.Type == "usage" {
			out = append(out, e)
		}
	}
	return out
}

func TestResearchReportsThePeakPromptAgainstTheWindow(t *testing.T) {
	t.Parallel()
	_, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "search_documents", args: `{"query":"invoices"}`}}, promptTokens: 1200},
		scriptedTurn{content: "ready", promptTokens: 4800},
		scriptedTurn{content: "An answer."},
	)

	var events []ResearchEvent
	result, err := agent.Research(context.Background(), ResearchRequest{
		Thread:        []ThreadMessage{{Role: "user", Content: "what did I pay?"}},
		ContextWindow: 200000,
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			return hitsFor("doc1"), nil
		},
		Read: func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) { return nil, nil },
	}, func(e ResearchEvent) { events = append(events, e) })
	if err != nil {
		t.Fatalf("Research: %v", err)
	}

	// One per completion the main thread made: two tool rounds and the answer.
	reported := usageEvents(events)
	if len(reported) != 3 {
		t.Fatalf("usage events = %d, want 3", len(reported))
	}
	if reported[0].PromptTokens != 1200 {
		t.Fatalf("first usage = %d, want the provider's 1200", reported[0].PromptTokens)
	}
	if reported[0].ContextWindow != 200000 {
		t.Fatalf("window = %d, want it carried through", reported[0].ContextWindow)
	}

	// Peak, not sum: the rounds resend one growing conversation, so adding them
	// up would claim a turn used several times the context it did.
	if result.Usage.PeakPrompt != 4800 {
		t.Fatalf("peak = %d, want the largest single request (4800)", result.Usage.PeakPrompt)
	}
	if result.Usage.ContextWindow != 200000 {
		t.Fatalf("result window = %d", result.Usage.ContextWindow)
	}

	// The answer phase streams, and the harness reports no usage there, so some
	// round of this run was estimated. The peak was not, and the flag describes
	// the number being shown -- otherwise a counted figure renders as a guess.
	if result.Usage.Estimated {
		t.Fatal("a counted peak was marked estimated")
	}
}

func TestResearchEstimatesWhenTheProviderCountsNothing(t *testing.T) {
	t.Parallel()
	// The harness omits the usage object unless asked, which is how a provider
	// that reports nothing answers.
	_, agent := newResearchAgent(t,
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "An answer."},
	)

	var events []ResearchEvent
	result, err := agent.Research(context.Background(), ResearchRequest{
		Thread:        []ThreadMessage{{Role: "user", Content: "what did I pay?"}},
		ContextWindow: 8000,
		Search:        func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) { return nil, nil },
		Read:          func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) { return nil, nil },
	}, func(e ResearchEvent) { events = append(events, e) })
	if err != nil {
		t.Fatalf("Research: %v", err)
	}

	if !result.Usage.Estimated {
		t.Fatal("usage should be marked estimated when the provider reported none")
	}
	// The system prompt alone is thousands of characters, so the estimate is
	// well clear of zero; the exact number is not the contract.
	if result.Usage.PeakPrompt <= 0 {
		t.Fatalf("estimated peak = %d, want a positive estimate", result.Usage.PeakPrompt)
	}
	for _, e := range usageEvents(events) {
		if !e.Estimated {
			t.Fatalf("usage event not marked estimated: %+v", e)
		}
	}
}

func TestResearchSuppressesRepeatedIdenticalCalls(t *testing.T) {
	t.Parallel()
	turns := make([]scriptedTurn, 0, 6)
	for range 5 {
		turns = append(turns, scriptedTurn{toolCalls: []scriptedToolCall{
			{name: "search_documents", args: `{"query":"same"}`},
		}})
	}
	turns = append(turns, scriptedTurn{content: "done"})
	_, agent := newResearchAgent(t, turns...)

	searches := 0
	if _, err := agent.Research(context.Background(), ResearchRequest{
		Thread: []ThreadMessage{{Role: "user", Content: "anything"}},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			searches++
			return hitsFor("doc1"), nil
		},
		Read: func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) {
			return nil, nil
		},
	}, nil); err != nil {
		t.Fatalf("Research: %v", err)
	}
	if searches != 1 {
		t.Fatalf("identical query hit the index %d times, want 1", searches)
	}
}

func TestResearchStopsAfterStalledRounds(t *testing.T) {
	t.Parallel()
	// Distinct queries that surface nothing: the stall detector ends this.
	turns := make([]scriptedTurn, 0, 30)
	for i := range 30 {
		turns = append(turns, scriptedTurn{toolCalls: []scriptedToolCall{
			{name: "search_documents", args: fmt.Sprintf(`{"query":"nothing %d"}`, i)},
		}})
	}
	_, agent := newResearchAgent(t, turns...)

	searches := 0
	if _, err := agent.Research(context.Background(), ResearchRequest{
		Thread: []ThreadMessage{{Role: "user", Content: "anything"}},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			searches++
			return nil, nil
		},
		Read: func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) {
			return nil, nil
		},
	}, nil); err != nil {
		t.Fatalf("Research: %v", err)
	}
	if searches != maxStalledRounds {
		t.Fatalf("searches = %d, want %d", searches, maxStalledRounds)
	}
}

func TestResearchRefusesToReadUnseenDocuments(t *testing.T) {
	t.Parallel()
	_, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "read_documents", args: `{"ids":["secret"]}`}}},
		scriptedTurn{content: "done"},
	)

	reads := 0
	if _, err := agent.Research(context.Background(), ResearchRequest{
		Thread: []ThreadMessage{{Role: "user", Content: "read someone else's document"}},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			return nil, nil
		},
		Read: func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) {
			reads++
			return nil, nil
		},
	}, nil); err != nil {
		t.Fatalf("Research: %v", err)
	}
	if reads != 0 {
		t.Fatal("agent read an id it never found through search")
	}
}

func TestValidateCitationsUnwrapsInventedDocuments(t *testing.T) {
	t.Parallel()
	seen := map[string]struct{}{"real1": {}}
	got := validateCitations(
		"See [Real invoice](/document/real1) and [Made up](/document/fake9).",
		seen,
	)
	if !strings.Contains(got, "[Real invoice](/document/real1)") {
		t.Fatalf("real citation was dropped: %q", got)
	}
	if strings.Contains(got, "/document/fake9") {
		t.Fatalf("invented citation survived: %q", got)
	}
	if !strings.Contains(got, "Made up") {
		t.Fatalf("invented citation text should remain as plain text: %q", got)
	}
}

func TestLinkedDocumentIDsAndMentionText(t *testing.T) {
	t.Parallel()
	question := "Compare [Lease](/document/a1) with [Old lease](/document/b2) and [Lease](/document/a1)"
	if got := LinkedDocumentIDs(question); !slices.Equal(got, []string{"a1", "b2"}) {
		t.Fatalf("LinkedDocumentIDs = %v, want [a1 b2]", got)
	}
	if got := MentionText(question); got != "Compare @Lease with @Old lease and @Lease" {
		t.Fatalf("MentionText = %q", got)
	}
}

func TestDecodeReadArgsAcceptsLooseShapes(t *testing.T) {
	t.Parallel()
	args, err := decodeReadArgs(`{"ids":["b"," a ","a",""]}`)
	if err != nil {
		t.Fatalf("decodeReadArgs: %v", err)
	}
	if len(args.IDs) != 2 || args.IDs[0] != "a" || args.IDs[1] != "b" {
		t.Fatalf("ids = %v, want deduped and sorted [a b]", args.IDs)
	}

	// Models reach for a singular id often enough to be worth accepting.
	if args, err = decodeReadArgs(`{"id":"solo"}`); err != nil || len(args.IDs) != 1 || args.IDs[0] != "solo" {
		t.Fatalf("singular id form = %v err=%v", args.IDs, err)
	}
	if _, err := decodeReadArgs(`{"nope":1}`); err == nil {
		t.Fatal("expected an error when no ids are present")
	}

	// focus rides along on both shapes.
	args, err = decodeReadArgs(`{"ids":["a"],"focus":"total due"}`)
	if err != nil || args.Focus != "total due" {
		t.Fatalf("focus = %+v err=%v", args, err)
	}
	args, err = decodeReadArgs(`{"id":"a","focus":"total due"}`)
	if err != nil || args.Focus != "total due" {
		t.Fatalf("focus on the singular form = %+v err=%v", args, err)
	}
}

func TestBuildResearchSystemPromptDemandsReadingBeforeClaiming(t *testing.T) {
	t.Parallel()
	prompt := buildResearchSystemPrompt("en,de", "en", []string{"invoice"}, false)
	for _, want := range []string{
		"read_documents",
		"Never state what a document contains without reading it",
		"the user attached them as the place to start: read those first",
		"invoice",
		"en,de",
		answerLanguageRule,
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("research prompt missing %q: %s", want, prompt)
		}
	}
	// The answer instruction is itself an English user message, so "the latest
	// message" would name it rather than the question.
	if instruction := researchAnswerInstruction(false, false); !strings.Contains(instruction, answerLanguageRule) || strings.Contains(instruction, "latest message") {
		t.Fatalf("answer instruction does not pin the question's language: %s", instruction)
	}
}

// The failure that looks most like success: the answer stream dies part-way
// through, tokens have already reached the user, and the text kept is a
// fragment. Keeping it is right; presenting it as the whole answer is not.
func TestResearchMarksACutOffAnswerIncomplete(t *testing.T) {
	t.Parallel()
	_, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "search_documents", args: `{"query":"car insurance"}`}}},
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "You paid 200 EUR in total, and the rest of this answer never arrives.", cutOff: true},
	)

	var events []ResearchEvent
	result, err := agent.Research(context.Background(), ResearchRequest{
		Thread: []ThreadMessage{{Role: "user", Content: "how much did I pay?"}},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			return hitsFor("doc1"), nil
		},
		Read: func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) {
			return nil, nil
		},
	}, func(e ResearchEvent) { events = append(events, e) })
	if err != nil {
		t.Fatalf("Research: %v", err)
	}

	if !result.Incomplete {
		t.Fatalf("a cut-off answer was reported as complete: %q", result.Reply)
	}
	// The partial text is kept: the user watched it arrive, and replacing it
	// with nothing would be worse than saying it is unfinished.
	if !strings.Contains(result.Reply, "You paid") {
		t.Fatalf("partial answer was discarded: %q", result.Reply)
	}
	var streamed strings.Builder
	for _, e := range events {
		if e.Type == "delta" {
			streamed.WriteString(e.Content)
		}
	}
	if streamed.Len() == 0 {
		t.Fatal("no deltas reached the client before the cut")
	}
}

// The control for the test above: the same path with an intact stream.
func TestResearchAnswerCompletesNormally(t *testing.T) {
	t.Parallel()
	h, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "search_documents", args: `{"query":"car insurance"}`}}},
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "You paid 200 EUR in total."},
	)

	result, err := agent.Research(context.Background(), ResearchRequest{
		Thread: []ThreadMessage{{Role: "user", Content: "how much did I pay?"}},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			return hitsFor("doc1"), nil
		},
		Read: func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) {
			return nil, nil
		},
	}, nil)
	if err != nil {
		t.Fatalf("Research: %v", err)
	}
	if result.Incomplete {
		t.Fatalf("a complete answer was flagged incomplete: %q", result.Reply)
	}

	// Nothing caps the answer any more: what the model may spend on it is
	// the provider's business.
	last := h.request(h.requestCount() - 1)
	if _, ok := last["max_tokens"]; ok {
		t.Fatalf("answer phase declared max_tokens: %v", last)
	}
}

func TestEncodeSearchResultsKeepsEveryDocument(t *testing.T) {
	t.Parallel()
	hits := hitsFor("doc1", "doc2", "doc3", "doc4", "doc5")
	content, err := encodeSearchResults(context.Background(), SearchDocumentsArgs{Query: "invoice"}, hits, nil)
	if err != nil {
		t.Fatalf("encodeSearchResults: %v", err)
	}
	decoded := assertValidJSON(t, content)
	docs, ok := decoded["documents"].([]any)
	if !ok || len(docs) != len(hits) {
		t.Fatalf("documents = %v, want all %d hits", decoded["documents"], len(hits))
	}
	if count, _ := decoded["count"].(float64); int(count) != len(hits) {
		t.Fatalf("count = %v, want %d", decoded["count"], len(hits))
	}
	// A run is limited only by what the provider accepts.
	if _, ok := decoded["context_chars_left"]; ok {
		t.Fatalf("the result still reports a context budget: %s", content)
	}
}

func assertValidJSON(t *testing.T, content string) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal([]byte(content), &decoded); err != nil {
		t.Fatalf("tool result is not valid JSON (%v): %s", err, content)
	}
	return decoded
}

func hitsWithPassages(n int, passageRunes int) []DocumentHit {
	hits := make([]DocumentHit, 0, n)
	for i := range n {
		id := fmt.Sprintf("doc%d", i)
		hit := DocumentHit{
			ID:         id,
			Title:      "Doc " + id,
			Summary:    strings.Repeat("s", 200),
			OCRSnippet: "…snippet…",
		}
		for range 3 {
			hit.Passages = append(hit.Passages, Passage{Text: strings.Repeat("p", passageRunes)})
		}
		hits = append(hits, hit)
	}
	return hits
}

// The one thing the encoder still decides: ocr_snippet is the first passage
// shortened, so sending both spends the conversation twice on one sentence.
func TestEncodeSearchResultsDropsTheSnippetBesidePassages(t *testing.T) {
	t.Parallel()
	hits := hitsWithPassages(4, 400)

	decoded := assertValidJSON(t, mustEncode(t, hits))
	docs, _ := decoded["documents"].([]any)
	if len(docs) != 4 {
		t.Fatalf("documents = %d, want every hit", len(docs))
	}
	first, _ := docs[0].(map[string]any)
	if passages, _ := first["passages"].([]any); len(passages) != 3 {
		t.Fatalf("every passage should survive, got %d", len(passages))
	}
	if _, ok := first["ocr_snippet"]; ok {
		t.Fatalf("ocr_snippet was paid for alongside passages: %v", first)
	}
	if summary, _ := first["summary"].(string); summary == "" {
		t.Fatalf("the summary should survive: %v", first)
	}

	// With no passages the snippet is all the evidence there is, so it stays.
	bare := hitsFor("doc1")
	bare[0].OCRSnippet = "…snippet…"
	only := assertValidJSON(t, mustEncode(t, bare))
	item, _ := only["documents"].([]any)[0].(map[string]any)
	if snippet, _ := item["ocr_snippet"].(string); snippet != "…snippet…" {
		t.Fatalf("a hit with no passages lost its snippet: %v", item)
	}

	// A hit the index found by a field value shows that value.
	bare[0].Fields = map[string]any{"Note": "Testnotiz"}
	item, _ = assertValidJSON(t, mustEncode(t, bare))["documents"].([]any)[0].(map[string]any)
	if fields, _ := item["fields"].(map[string]any); fields["Note"] != "Testnotiz" {
		t.Fatalf("a hit lost its field values: %v", item)
	}
}

func mustEncode(t *testing.T, hits []DocumentHit) string {
	t.Helper()
	content, err := encodeSearchResults(context.Background(), SearchDocumentsArgs{Query: "invoice"}, hits, nil)
	if err != nil {
		t.Fatalf("encodeSearchResults: %v", err)
	}
	return content
}

// The follow-up question: "and what does the second one say about the
// deductible?" must not have to invent a query that rediscovers a document the
// conversation has already read.
func TestResearchReadsDocumentsCitedEarlierWithoutSearching(t *testing.T) {
	t.Parallel()
	_, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "read_documents", args: `{"ids":["prior1"],"focus":"deductible"}`}}},
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "The deductible is 300 EUR, see [Prior policy](/document/prior1)."},
	)

	searches := 0
	var gotRequest ReadRequest
	result, err := agent.Research(context.Background(), ResearchRequest{
		Thread:         []ThreadMessage{{Role: "user", Content: "what is the deductible?"}},
		PriorDocuments: []DocumentHit{{ID: "prior1", Title: "Prior policy", Passages: []Passage{{Text: "stale"}}}},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			searches++
			return nil, nil
		},
		Read: func(_ context.Context, req ReadRequest) ([]DocumentContent, error) {
			gotRequest = req
			return []DocumentContent{{ID: "prior1", Title: "Prior policy", Text: "Deductible 300 EUR"}}, nil
		},
	}, nil)
	if err != nil {
		t.Fatalf("Research: %v", err)
	}
	if searches != 0 {
		t.Fatalf("a document already seen this conversation should be readable without searching, got %d searches", searches)
	}
	if len(gotRequest.IDs) != 1 || gotRequest.IDs[0] != "prior1" {
		t.Fatalf("read ids = %v", gotRequest.IDs)
	}
	if gotRequest.Focus != "deductible" {
		t.Fatalf("focus = %q", gotRequest.Focus)
	}
	if !strings.Contains(result.Reply, "/document/prior1") {
		t.Fatalf("citation to a prior document was unwrapped: %q", result.Reply)
	}
	// Cited, so it joins this turn's results -- the link has to resolve to a card.
	if len(result.Documents) != 1 || result.Documents[0].ID != "prior1" {
		t.Fatalf("documents = %#v", result.Documents)
	}
	if len(result.Documents[0].Passages) != 0 {
		t.Fatalf("passages selected for an earlier question were carried forward: %#v", result.Documents[0].Passages)
	}
}

// The other half: carried evidence is readable, but it is not a result of this
// turn until the answer says it is.
func TestResearchDoesNotListUncitedPriorDocuments(t *testing.T) {
	t.Parallel()
	_, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "search_documents", args: `{"query":"lease"}`}}},
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "The rent is 900 EUR, see [Doc doc1](/document/doc1)."},
	)

	result, err := agent.Research(context.Background(), ResearchRequest{
		Thread:         []ThreadMessage{{Role: "user", Content: "what is the rent?"}},
		PriorDocuments: []DocumentHit{{ID: "prior1", Title: "Prior policy"}},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			return hitsFor("doc1"), nil
		},
		Read: func(_ context.Context, _ ReadRequest) ([]DocumentContent, error) {
			return nil, nil
		},
	}, nil)
	if err != nil {
		t.Fatalf("Research: %v", err)
	}
	if len(result.Documents) != 1 || result.Documents[0].ID != "doc1" {
		t.Fatalf("an uncited prior document was listed as a result: %#v", result.Documents)
	}
}

// Re-reading the same ids is normally suppressed as a repeat, but asking a
// different question of them selects different passages and counts as progress.
func TestResearchRereadsWithANewFocus(t *testing.T) {
	t.Parallel()
	_, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "search_documents", args: `{"query":"lease"}`}}},
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "read_documents", args: `{"ids":["doc1"],"focus":"rent"}`}}},
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "read_documents", args: `{"ids":["doc1"],"focus":"notice period"}`}}},
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "done"},
	)

	var focuses []string
	if _, err := agent.Research(context.Background(), ResearchRequest{
		Thread: []ThreadMessage{{Role: "user", Content: "summarise the lease"}},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			return hitsFor("doc1"), nil
		},
		Read: func(_ context.Context, req ReadRequest) ([]DocumentContent, error) {
			focuses = append(focuses, req.Focus)
			return []DocumentContent{{
				ID:              "doc1",
				Title:           "Doc doc1",
				Text:            "… " + req.Focus + " …",
				Excerpted:       true,
				PassagesOmitted: 2,
			}}, nil
		},
	}, nil); err != nil {
		t.Fatalf("Research: %v", err)
	}
	if len(focuses) != 2 || focuses[0] != "rent" || focuses[1] != "notice period" {
		t.Fatalf("focuses = %v, want both reads to reach the reader", focuses)
	}
}

func TestResearchPromptExplainsFocus(t *testing.T) {
	t.Parallel()
	prompt := buildResearchSystemPrompt("en,de", "en", []string{"invoice"}, false)
	for _, want := range []string{
		"Pass focus to steer the excerpt",
		"survey_documents once",
		"count_documents with the filters",
		"cited earlier in this conversation can be read by id",
		"verbatim passages",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("research prompt missing %q: %s", want, prompt)
		}
	}
	// Nothing in the prompt may point the model at a budget it no longer has.
	for _, gone := range []string{"context_chars_left", "next_offset", "truncated"} {
		if strings.Contains(prompt, gone) {
			t.Fatalf("research prompt still mentions %q: %s", gone, prompt)
		}
	}

	tools := researchTools()
	var read *shared.FunctionDefinitionParam
	for i := range tools {
		if def := tools[i].GetFunction(); def != nil && def.Name == "read_documents" {
			read = def
		}
	}
	if read == nil {
		t.Fatal("read_documents is not declared")
	}
	props, _ := read.Parameters["properties"].(map[string]any)
	for _, want := range []string{"ids", "focus"} {
		if _, ok := props[want]; !ok {
			t.Fatalf("read_documents schema is missing %q: %v", want, props)
		}
	}
	if _, ok := props["offset"]; ok {
		t.Fatalf("read_documents still advertises offset: %v", props)
	}
}

// read_documents must answer about every id asked for, not a slice of them.
func TestResearchReadsEveryRequestedID(t *testing.T) {
	t.Parallel()
	const n = 25
	ids := make([]string, n)
	for i := range ids {
		ids[i] = fmt.Sprintf("doc%d", i+1)
	}
	args, err := json.Marshal(map[string]any{"ids": ids})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	_, agent := newResearchAgent(t,
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "search_documents", args: `{"query":"everything"}`}}},
		scriptedTurn{toolCalls: []scriptedToolCall{{name: "read_documents", args: string(args)}}},
		scriptedTurn{content: "ready"},
		scriptedTurn{content: "done"},
	)

	var readIDs []string
	_, err = agent.Research(context.Background(), ResearchRequest{
		Thread: []ThreadMessage{{Role: "user", Content: "read them all"}},
		Search: func(_ context.Context, _ SearchDocumentsArgs) ([]DocumentHit, error) {
			return hitsFor(ids...), nil
		},
		Read: func(_ context.Context, req ReadRequest) ([]DocumentContent, error) {
			readIDs = append([]string{}, req.IDs...)
			docs := make([]DocumentContent, 0, len(req.IDs))
			for _, id := range req.IDs {
				docs = append(docs, DocumentContent{ID: id, Title: "Doc " + id, Text: "text"})
			}
			return docs, nil
		},
	}, nil)
	if err != nil {
		t.Fatalf("Research: %v", err)
	}
	if len(readIDs) != n {
		t.Fatalf("read %d ids, want all %d — a per-call cap is hiding documents", len(readIDs), n)
	}
}

func TestSearchPromptAnswersFromPassages(t *testing.T) {
	t.Parallel()
	prompt := buildSearchSystemPrompt("en,de", "en", nil, false)
	for _, want := range []string{
		"verbatim passages",
		"When a passage literally contains the answer",
		"suggest Research mode",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("search prompt missing %q: %s", want, prompt)
		}
	}
	if desc := searchDocumentsTools()[0].GetFunction().Description.Value; !strings.Contains(desc, "verbatim passages") {
		t.Fatalf("search_documents description does not promise passages: %q", desc)
	}
}

func TestValidateCitationsToleratesAPageAnchor(t *testing.T) {
	t.Parallel()
	seen := map[string]struct{}{"real1": {}}
	got := validateCitations("See [Invoice](/document/real1?page=3).", seen)
	if !strings.Contains(got, "/document/real1?page=3") {
		t.Fatalf("a page anchor unwrapped a real citation: %q", got)
	}
	got = validateCitations("See [Nope](/document/fake9?page=3).", seen)
	if strings.Contains(got, "/document/") {
		t.Fatalf("an invented citation survived its page anchor: %q", got)
	}
}
