package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"

	"lemmary/backend/internal/aiprovider"
	"lemmary/backend/internal/logfmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
)

const (
	// maxSearchToolRounds is the whole of Search mode: expand the request into
	// keywords, run the lookups, look once more for what they missed, answer.
	// Questions that need more belong in Research mode.
	maxSearchToolRounds = 2
)

// Passage is a verbatim slice of a document's text, quoted by a search hit.
// Page is filled only when the extraction preserved page boundaries, which no
// current OCR provider does.
type Passage struct {
	Page int    `json:"page,omitempty"`
	Text string `json:"text"`
}

type DocumentHit struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	DocumentDate string `json:"document_date,omitempty"`
	Summary      string `json:"summary,omitempty"`
	// OCRSnippet is the first passage shortened for display. Kept filled even
	// when Passages is set: it is what the stored turn and the card show.
	OCRSnippet string `json:"ocr_snippet,omitempty"`
	// Passages are the verbatim pieces of the document that matched. One to
	// three: enough that a hit is evidence rather than a filename.
	Passages      []Passage `json:"passages,omitempty"`
	DocumentType  string    `json:"document_type,omitempty"`
	Correspondent string    `json:"correspondent,omitempty"`
	Tags          []string  `json:"tags,omitempty"`
	// Fields are the admin-defined fields' values by name. The index matches
	// them, so a hit found by one is unexplained without them.
	Fields map[string]any `json:"fields,omitempty"`
}

type SearchDocumentsArgs struct {
	Query         string   `json:"query"`
	DateFrom      string   `json:"date_from,omitempty"`
	DateTo        string   `json:"date_to,omitempty"`
	DocumentType  string   `json:"document_type,omitempty"`
	Correspondent string   `json:"correspondent,omitempty"`
	Tags          []string `json:"tags,omitempty"`
	// Undated keeps only documents without a date, and overrides the dates.
	Undated bool `json:"undated,omitempty"`
	// Limit is still decoded because models emit it from the old "1-20" tool
	// schema, and ignored by the retriever.
	Limit int `json:"limit,omitempty"`
}

// label is what a progress line says was searched for.
func (a SearchDocumentsArgs) label() string {
	if query := strings.TrimSpace(a.Query); query != "" {
		return query
	}
	parts := append([]string{a.Correspondent, a.DocumentType}, a.Tags...)
	if !a.Undated && (a.DateFrom != "" || a.DateTo != "") {
		parts = append(parts, strings.TrimSpace(a.DateFrom+" – "+a.DateTo))
	}
	return strings.Join(slices.DeleteFunc(parts, func(part string) bool { return strings.TrimSpace(part) == "" }), ", ")
}

// decodeSearchArgs coerces scalar-kind mismatches (a numeric query, a
// stringified limit) instead of dropping the whole call: models routinely get
// JSON scalar types wrong, especially via the DSML path.
func decodeSearchArgs(data string) (SearchDocumentsArgs, error) {
	var args SearchDocumentsArgs
	if err := json.Unmarshal([]byte(data), &args); err == nil {
		return args, nil
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(data), &raw); err != nil {
		return args, err
	}
	return SearchDocumentsArgs{
		Query:         coerceString(raw["query"]),
		DateFrom:      coerceString(raw["date_from"]),
		DateTo:        coerceString(raw["date_to"]),
		DocumentType:  coerceString(raw["document_type"]),
		Correspondent: coerceString(raw["correspondent"]),
		Tags:          coerceStringSlice(raw["tags"]),
		Undated:       coerceBool(raw["undated"]),
		Limit:         coerceInt(raw["limit"]),
	}, nil
}

func coerceString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	default:
		return ""
	}
}

func coerceStringSlice(v any) []string {
	switch t := v.(type) {
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			if s := coerceString(item); s != "" {
				out = append(out, s)
			}
		}
		return out
	case string:
		if strings.TrimSpace(t) == "" {
			return nil
		}
		return []string{t}
	default:
		return nil
	}
}

func coerceInt(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(t))
		return n
	default:
		return 0
	}
}

// DocumentSearcher runs a user-scoped keyword search against the document archive.
type DocumentSearcher func(ctx context.Context, args SearchDocumentsArgs) ([]DocumentHit, error)

// SearchOptions is what the prompt needs to know about the retriever: the
// instructions differ with what a search can find.
type SearchOptions struct {
	// DenseRetrieval is set when searches also match by meaning, across
	// languages. The prompt then stops asking for one search per language.
	DenseRetrieval bool
	// PriorDocuments are the documents earlier turns showed, so a follow-up can
	// link one again without searching for it.
	PriorDocuments []DocumentHit
	// Count backs count_documents; nil leaves the tool out.
	Count DocumentCounter
}

// Searcher answers from what a search or two turns up, with no tools beyond
// searching and counting, and stores nothing between turns.
type Searcher interface {
	// Search finds documents and answers from their metadata and snippets.
	Search(ctx context.Context, messages []ChatMessage, availableTags []string, search DocumentSearcher, opts SearchOptions) (reply string, hits []DocumentHit, err error)
}

// Researcher runs the agent loop: it reads what it finds, reports each step as
// it goes, and keeps its conversation, so the next question builds on this
// one's work rather than repeating it.
//
// Separate from Searcher because the two have stopped resembling each other.
// One is a completion; the other is a thread with storage, a resume and a
// context budget. One implementation still satisfies both.
type Researcher interface {
	Research(ctx context.Context, req ResearchRequest, emit func(ResearchEvent)) (ResearchResult, error)
	// SystemPrompt is the instruction a new conversation opens with, so the
	// caller that stores the thread can store it first and replay it after.
	SystemPrompt(req ResearchRequest) string
}

// SearchAgent is both, which is what the provider binding builds.
type SearchAgent interface {
	Searcher
	Researcher
}

type openAISearchAgent struct {
	client         *OpenAIClient
	languages      string
	resultLanguage string
}

// The shared AI timeout is sized for one extraction call. A search or research
// round replays the whole thread to a reasoning model and comes back as one
// blocking reply, so a legitimate late round outlives it. The run budget in
// appapi is the backstop against a stuck provider, not this timeout.
const minSearchTimeout = 10 * time.Minute

func searchTimeout(shared time.Duration) time.Duration {
	if shared < minSearchTimeout {
		return minSearchTimeout
	}
	return shared
}

func NewSearchAgent(sdk, apiKey, model, baseURL string, timeout time.Duration, languages, resultLanguage string, logger *slog.Logger, extra ...option.RequestOption) SearchAgent {
	return &openAISearchAgent{
		client:         NewOpenAIClient(sdk, apiKey, model, baseURL, "", "", searchTimeout(timeout), logger, extra...),
		languages:      strings.TrimSpace(languages),
		resultLanguage: strings.TrimSpace(resultLanguage),
	}
}

func (a *openAISearchAgent) Search(ctx context.Context, messages []ChatMessage, availableTags []string, search DocumentSearcher, opts SearchOptions) (string, []DocumentHit, error) {
	if a.client.apiKey == "" {
		return "", nil, fmt.Errorf("AI API key is not configured")
	}
	if search == nil {
		return "", nil, fmt.Errorf("document searcher is required")
	}
	ctx = aiprovider.EnsureSession(ctx, "search")

	maxRounds := maxSearchToolRounds

	apiMessages, err := searchConversation(buildSearchSystemPrompt(a.languages, a.resultLanguage, availableTags, opts.DenseRetrieval), messages)
	if err != nil {
		return "", nil, err
	}

	tools := searchDocumentsTools()
	if opts.Count != nil {
		tools = append(tools, countDocumentsTool())
	}
	allHits := make([]DocumentHit, 0)
	seenIDs := map[string]struct{}{}

	for round := 0; round <= maxRounds; round++ {
		allowTools := round < maxRounds
		msg, err := a.completeSearchRound(ctx, apiMessages, tools, round, allowTools)
		if err != nil {
			return "", nil, err
		}

		dsmlCalls := contentToolCalls(msg)
		hasToolCalls := len(msg.ToolCalls) > 0 || len(dsmlCalls) > 0

		// Final round, or a plain answer: return user-facing text only.
		if !allowTools || !hasToolCalls {
			reply, hits := a.finishSearch(ctx, msg.Content, apiMessages, allHits, allowTools)
			reply, hits = citedFirst(reply, hits, opts.PriorDocuments)
			return reply, hits, nil
		}

		if len(msg.ToolCalls) > 0 {
			apiMessages = append(apiMessages, assistantTurn(msg))
			for _, call := range msg.ToolCalls {
				result := a.executeToolCall(ctx, search, opts.Count, call.ID, call.Function.Name, call.Function.Arguments, &allHits, seenIDs)
				apiMessages = append(apiMessages, openai.ToolMessage(result.Content, call.ID))
			}
			apiMessages = append(apiMessages, openai.UserMessage(searchLinkRule))
		} else {
			// DSML models put tool calls in content; results go back as a user message.
			apiMessages = append(apiMessages, openai.AssistantMessage(msg.Content))
			results := make([]toolExecResult, 0)
			for _, call := range dsmlCalls {
				result := a.executeToolCall(ctx, search, opts.Count, call.ID, call.Name, call.Arguments, &allHits, seenIDs)
				results = append(results, result)
			}
			apiMessages = append(apiMessages, openai.UserMessage(formatDSMLToolResults(results, round+1 < maxRounds)+searchLinkRule))
		}
	}

	return finalizeSearchReply("", allHits), allHits, nil
}

// filterRules are the two ways a filter loses documents without saying so.
const filterRules = `When the filters alone say which documents are meant -- everything from one correspondent, a whole year -- leave query out, and every document they match counts, whatever its wording.
A date range leaves out documents that have no date. A result says how many; call again with undated set when they may matter.`

// searchLinkRule goes on the turn that answers as well as in the system
// prompt: the cards follow the links, and an answer naming documents in prose
// leaves them in search order.
const searchLinkRule = "Link every document you name as [Document title](/document/<id>), with ids from the tool results or from links in earlier answers."

// citedFirst unwraps links to documents the model was never shown and puts the
// linked ones first, so the cap on stored hits never drops what the answer is
// about. An earlier turn's document becomes a card again once linked. A fresh
// hit wins over a prior one, and the first prior one (an attachment, read just
// now) over a stored snapshot.
func citedFirst(reply string, hits, prior []DocumentHit) (string, []DocumentHit) {
	byID := make(map[string]DocumentHit, len(hits)+len(prior))
	for _, hit := range hits {
		byID[hit.ID] = hit
	}
	for _, hit := range prior {
		if _, ok := byID[hit.ID]; !ok {
			byID[hit.ID] = hit
		}
	}
	reply = validateCitations(reply, byID)
	return reply, linkedFirst(reply, hits, byID)
}

// linkedFirst is hits with the documents reply links moved to the front, taken
// from byID, which may hold more than hits.
func linkedFirst(reply string, hits []DocumentHit, byID map[string]DocumentHit) []DocumentHit {
	cited := LinkedDocumentIDs(reply)
	out := make([]DocumentHit, 0, len(hits)+len(cited))
	for _, id := range cited {
		if hit, ok := byID[id]; ok {
			out = append(out, hit)
		}
	}
	for _, hit := range hits {
		if !slices.Contains(cited, hit.ID) {
			out = append(out, hit)
		}
	}
	return out
}

func searchConversation(systemPrompt string, messages []ChatMessage) ([]openai.ChatCompletionMessageParamUnion, error) {
	apiMessages := make([]openai.ChatCompletionMessageParamUnion, 0, len(messages)+1+maxSearchToolRounds*4)
	apiMessages = append(apiMessages, openai.SystemMessage(systemPrompt))
	for _, msg := range messages {
		role := strings.TrimSpace(msg.Role)
		content := strings.TrimSpace(msg.Content)
		if role == "" || content == "" {
			continue
		}
		if role != "user" && role != "assistant" {
			return nil, fmt.Errorf("invalid message role: %s", role)
		}
		if role == "user" {
			apiMessages = append(apiMessages, openai.UserMessage(content))
		} else {
			apiMessages = append(apiMessages, openai.AssistantMessage(content))
		}
	}
	if len(apiMessages) < 2 {
		return nil, fmt.Errorf("at least one user message is required")
	}
	return apiMessages, nil
}

func (a *openAISearchAgent) completeSearchRound(
	ctx context.Context,
	apiMessages []openai.ChatCompletionMessageParamUnion,
	tools []openai.ChatCompletionToolUnionParam,
	round int,
	allowTools bool,
) (openai.ChatCompletionMessage, error) {
	params := openai.ChatCompletionNewParams{
		Model:       shared.ChatModel(a.client.model),
		Messages:    apiMessages,
		Temperature: CompletionTemperature(a.client.model, 0.2),
	}
	// Tools stay declared on every round: OpenAI-compatible endpoints reject
	// a bare tool_choice with no tools array, which would 400 the final round.
	params.Tools = tools
	if allowTools {
		params.ToolChoice = openai.ChatCompletionToolChoiceOptionUnionParam{
			OfAuto: openai.String("auto"),
		}
	} else {
		params.ToolChoice = openai.ChatCompletionToolChoiceOptionUnionParam{
			OfAuto: openai.String("none"),
		}
	}

	requestStart := time.Now()
	chatResp, err := a.client.Complete(ctx, params,
		"purpose", "search",
		"round", round,
		"allow_tools", allowTools,
		"messages", len(apiMessages),
	)
	if err != nil {
		a.client.logger.Error("search agent request failed",
			logfmt.Duration("duration", time.Since(requestStart)),
			slog.Any("error", err),
		)
		return openai.ChatCompletionMessage{}, fmt.Errorf("openai search completion: %w", err)
	}
	a.client.logger.Info("search agent response",
		"choices", len(chatResp.Choices),
		logfmt.Duration("duration", time.Since(requestStart)),
	)
	if len(chatResp.Choices) == 0 {
		return openai.ChatCompletionMessage{}, fmt.Errorf("openai returned no choices")
	}
	return chatResp.Choices[0].Message, nil
}

func (a *openAISearchAgent) finishSearch(
	ctx context.Context,
	content string,
	apiMessages []openai.ChatCompletionMessageParamUnion,
	hits []DocumentHit,
	allowTools bool,
) (string, []DocumentHit) {
	a.client.logger.Info("search agent finalizing",
		"allow_tools", allowTools,
		"dsml", ContentHasDSMLToolCalls(content),
		"content_chars", len(content),
		"hits", len(hits),
	)
	reply := finalizeSearchReply(content, hits)
	// If the model ignored "no tools" and emitted DSML again, force one
	// more answer-only turn while we still have hits to ground it.
	if !allowTools && ContentHasDSMLToolCalls(content) {
		forced, forcedHits, err := a.forceFinalAnswer(ctx, apiMessages, hits)
		if err == nil && strings.TrimSpace(forced) != "" && !replyLooksLikeToolMarkup(forced) {
			return forced, forcedHits
		}
	}
	return reply, hits
}

func (a *openAISearchAgent) forceFinalAnswer(
	ctx context.Context,
	apiMessages []openai.ChatCompletionMessageParamUnion,
	hits []DocumentHit,
) (string, []DocumentHit, error) {
	msgs := append([]openai.ChatCompletionMessageParamUnion{}, apiMessages...)
	msgs = append(msgs, openai.UserMessage(
		`Stop. Do not call any tools and do not output DSML/tool markup.
Write the final answer for the user in natural language only, based on the tool results already provided.
If nothing relevant was found, say so clearly.
`+searchLinkRule+"\n"+answerLanguageRule,
	))

	requestStart := time.Now()
	chatResp, err := a.client.Complete(ctx, openai.ChatCompletionNewParams{
		Model:       shared.ChatModel(a.client.model),
		Messages:    msgs,
		Temperature: CompletionTemperature(a.client.model, 0.2),
	}, "purpose", "search_final", "messages", len(msgs))
	if err != nil {
		a.client.logger.Error("search agent force-final failed",
			logfmt.Duration("duration", time.Since(requestStart)),
			slog.Any("error", err),
		)
		return "", hits, err
	}
	if len(chatResp.Choices) == 0 {
		return "", hits, fmt.Errorf("openai returned no choices")
	}
	return finalizeSearchReply(chatResp.Choices[0].Message.Content, hits), hits, nil
}

func finalizeSearchReply(content string, hits []DocumentHit) string {
	reply := stripDSMLMarkup(strings.TrimSpace(content))
	// Defense in depth: drop any leftover DSML-looking markup.
	if ContentHasDSMLToolCalls(reply) {
		reply = stripDSMLMarkup(reply)
	}
	if ContentHasDSMLToolCalls(reply) || replyLooksLikeToolMarkup(reply) {
		reply = ""
	}
	if reply != "" {
		return reply
	}
	return synthesizeSearchReply(hits)
}

// declaredToolNames is every tool either agent declares.
var declaredToolNames = sync.OnceValue(func() []string {
	var names []string
	for _, tool := range researchRunTools() {
		if fn := tool.GetFunction(); fn != nil {
			names = append(names, fn.Name)
		}
	}
	return names
})

func replyLooksLikeToolMarkup(s string) bool {
	lower := strings.ToLower(s)
	return slices.ContainsFunc(declaredToolNames(), func(name string) bool { return strings.Contains(lower, name) }) &&
		(strings.Contains(lower, "invoke") || strings.Contains(lower, "tool_calls") || strings.Contains(lower, "dsml"))
}

func synthesizeSearchReply(hits []DocumentHit) string {
	if len(hits) == 0 {
		return "No matching documents were found. Try different keywords, or switch to Research mode to have the archive read and analysed."
	}
	var b strings.Builder
	b.WriteString("Here are the documents I found:\n\n")
	for i, hit := range hits {
		if i >= 10 {
			fmt.Fprintf(&b, "\n…and %d more.", len(hits)-10)
			break
		}
		title := strings.TrimSpace(hit.Title)
		if title == "" {
			title = "Untitled document"
		}
		fmt.Fprintf(&b, "- **%s**", title)
		meta := make([]string, 0, 2)
		if hit.DocumentDate != "" {
			meta = append(meta, hit.DocumentDate)
		}
		if hit.DocumentType != "" {
			meta = append(meta, hit.DocumentType)
		}
		if len(meta) > 0 {
			b.WriteString(" (" + strings.Join(meta, " · ") + ")")
		}
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func (a *openAISearchAgent) executeToolCall(
	ctx context.Context,
	search DocumentSearcher,
	count DocumentCounter,
	callID, name, argumentsJSON string,
	allHits *[]DocumentHit,
	seenIDs map[string]struct{},
) toolExecResult {
	if name == "count_documents" && count != nil {
		return countForSearch(ctx, count, callID, name, argumentsJSON)
	}
	if name != "search_documents" {
		return toolExecResult{
			ID:      callID,
			Name:    name,
			Content: fmt.Sprintf(`{"error":"unknown tool: %s"}`, name),
		}
	}

	args, err := decodeSearchArgs(argumentsJSON)
	if err != nil {
		return toolExecResult{
			ID:      callID,
			Name:    name,
			Content: `{"error":"invalid tool arguments"}`,
		}
	}

	hits, err := search(ctx, args)
	if err != nil {
		return toolExecResult{
			ID:      callID,
			Name:    name,
			Content: fmt.Sprintf(`{"error":%q}`, err.Error()),
		}
	}

	for _, hit := range hits {
		if hit.ID == "" {
			continue
		}
		if _, ok := seenIDs[hit.ID]; ok {
			continue
		}
		seenIDs[hit.ID] = struct{}{}
		*allHits = append(*allHits, hit)
	}

	content, err := encodeSearchResults(ctx, args, hits, count)
	if err != nil {
		return toolExecResult{
			ID:      callID,
			Name:    name,
			Content: `{"error":"failed to encode search results"}`,
		}
	}
	return toolExecResult{ID: callID, Name: name, Content: content}
}

func countForSearch(ctx context.Context, count DocumentCounter, callID, name, argumentsJSON string) toolExecResult {
	args, refusal := countArgs(argumentsJSON)
	result := toolExecResult{ID: callID, Name: name, Content: refusal}
	if refusal != "" {
		return result
	}
	counted, err := count(ctx, args)
	if err != nil {
		result.Content = fmt.Sprintf(`{"error":%q}`, err.Error())
		return result
	}
	encoded, err := json.Marshal(counted)
	if err != nil {
		result.Content = `{"error":"failed to encode count"}`
		return result
	}
	result.Content = string(encoded)
	return result
}

func buildSearchSystemPrompt(languages, resultLanguage string, availableTags []string, dense bool) string {
	var b strings.Builder
	b.WriteString(`You help the user find documents in their personal archive.
The user may ask in broad natural language that keyword search alone cannot handle.
Use the search_documents tool to look up documents. Expand the request into concrete keywords and filters.
Search bilingual metadata (title/purpose/summary and their *_original fields) plus OCR text.
Prefer precise date_from/date_to, document_type, correspondent, or tags filters when the query implies them.
When filtering by tags, use exact names from the available archive tags list below — never invent tag names.
` + searchLinkRule + ` Never invent a document or an id.
If nothing relevant is found, say so clearly and suggest alternative search terms.
Be concise. ` + answerLanguageRule + `
Never output tool markup, DSML tags, or raw function-call XML in your final answer — only natural language and document links.
You have at most two rounds of tool calls. Make every call you need in the first. Use the second only when the first missed something: a filter that matched nothing, a passage that stops short of the answer, a better search term found in a result. Otherwise answer straight away.
A search result is a capped page, not the archive. For how-many questions also call count_documents in the first round, filtering by correspondent or tags rather than by a guessed type name.
` + filterRules + `
Each result carries verbatim passages from the document. When a passage literally contains the answer, give it directly and cite the document.
A result's fields are the values of custom fields set on the document, such as a note or a number. They count as much as a passage: quote them directly.
When answering would need more of a document than the passages and fields show, say what you found and suggest Research mode, which reads the documents.
`)

	b.WriteString(formatAvailableTagsPrompt(availableTags))
	b.WriteString(formatLanguagePrompt(languages, resultLanguage, dense))

	return b.String()
}

// formatLanguagePrompt tells the agent how languages figure in a search.
// With dense retrieval the same question in three languages returns the same
// fused list, so a search per language is a wasted round; the list is still
// shown, because a keyword hit on an exact term is spelled in the document's
// own language. Without dense retrieval, translation is the only thing that
// carries an English question to a German invoice.
func formatLanguagePrompt(languages, resultLanguage string, dense bool) string {
	if dense {
		var b strings.Builder
		b.WriteString(`
Search matches by meaning across languages: one search in the user's own wording covers documents written in any language`)
		if languages != "" {
			fmt.Fprintf(&b, ` (the archive holds: %s)`, languages)
		}
		b.WriteString(`.
Do not repeat a search translated into another language. Search again only for a different concept, a synonym with a different meaning, or different filters.
Spell exact terms that must match literally -- names, product codes, reference numbers -- as they appear in the documents.
`)
		return b.String()
	}
	if languages != "" {
		return fmt.Sprintf(`
Always try keyword searches across these archive languages (translate key terms as needed): %s.
Call search_documents multiple times when useful — once per language or synonym set.
`, languages)
	}
	var b strings.Builder
	b.WriteString(`
No fixed archive language list is configured. Expand keywords into the language of the user's query`)
	if resultLanguage != "" {
		fmt.Fprintf(&b, ` and into %s`, resultLanguage)
	}
	b.WriteString(`. Call search_documents multiple times when useful.
`)
	return b.String()
}

func formatAvailableTagsPrompt(tags []string) string {
	cleaned := make([]string, 0, len(tags))
	seen := map[string]struct{}{}
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		key := strings.ToLower(tag)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		cleaned = append(cleaned, tag)
	}
	if len(cleaned) == 0 {
		return `
Available archive tags: none are defined yet. Do not pass a tags filter.
`
	}
	return fmt.Sprintf(`
Available archive tags (pass exact names via the tags filter when relevant): %s.
`, strings.Join(cleaned, ", "))
}

func searchDocumentsTools() []openai.ChatCompletionToolUnionParam {
	return []openai.ChatCompletionToolUnionParam{openai.ChatCompletionFunctionTool(
		shared.FunctionDefinitionParam{
			Name: "search_documents",
			Description: openai.String("Search the user's document archive by meaning and by keywords, with optional filters. " +
				"Returns matching documents with 1-3 verbatim passages from each, and the custom field values set on them (fields)."),
			Parameters: shared.FunctionParameters{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type": "string",
						"description": "What to look for, as keywords or a short phrase. Leave it out to list what the filters match, newest first. " +
							"Matched against titles, summaries, custom field values and OCR text; not every word has to occur, so describe the thing rather than guessing its exact wording.",
					},
					"date_from": map[string]any{
						"type":        "string",
						"description": "Inclusive lower bound for document_date (YYYY-MM-DD).",
					},
					"date_to": map[string]any{
						"type":        "string",
						"description": "Inclusive upper bound for document_date (YYYY-MM-DD).",
					},
					"document_type": map[string]any{
						"type":        "string",
						"description": "Optional document type name filter (substring match).",
					},
					"correspondent": map[string]any{
						"type":        "string",
						"description": "Optional correspondent name filter (substring match).",
					},
					"tags": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "Optional tag name filters. Use exact names from the available archive tags list. Matches documents that have any of these tags.",
					},
					"undated": map[string]any{
						"type":        "boolean",
						"description": "Only documents that have no date, which date_from and date_to leave out. Use it instead of them.",
					},
				},
			},
		},
	)}
}
