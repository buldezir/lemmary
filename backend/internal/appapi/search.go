package appapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/pocketbase/dbx"

	"github.com/pocketbase/pocketbase/core"
	"lemmary/backend/internal/ai"
	"lemmary/backend/internal/aiprovider"
	"lemmary/backend/internal/chat"
	"lemmary/backend/internal/config"
	"lemmary/backend/internal/fulltext"
	"lemmary/backend/internal/i18n"
	"lemmary/backend/internal/metrics"
	"lemmary/backend/internal/strutil"
	"lemmary/backend/internal/websearch"
)

const maxAvailableTagNames = 500

type searchRequest struct {
	// SessionID continues an existing conversation; empty starts a new one.
	SessionID string `json:"session_id"`
	Content   string `json:"content"`
	Mode      string `json:"mode"`
	// RunID lets the client cancel this run explicitly: a run outlives its
	// connection, so hanging up does not stop it. Optional; omitting it costs
	// the ability to cancel, nothing else.
	RunID string `json:"run_id"`
	// The provider and model to open the conversation on, instead of the search
	// binding in Settings. Read only when SessionID is empty, as Mode is.
	ProviderID string `json:"provider_id"`
	Model      string `json:"model"`
	// Web lets this turn reach the public web. Per turn rather than stored with
	// the conversation: unlike Mode, nothing in the transcript depends on it,
	// and a metered tool is better defaulted off on every reload.
	Web bool `json:"web"`
	// Resume finishes a research turn whose run did not: no new question, the
	// stored thread is replayed and the loop re-entered where it stopped.
	Resume bool `json:"resume"`
	// Scope, when present, is every document the turn may reach: the ids the
	// page's filters matched. Per turn, as Web is. An empty list is refused
	// rather than read as no scope, which would widen it to the whole library.
	// Sorted on decoding, so membership is a binary search.
	Scope []string `json:"scope"`
	// Filters are what the page picked Scope with, kept on the session so that
	// reopening the chat restores them. Opaque here: only the page reads them.
	// Absent leaves the session's alone.
	Filters json.RawMessage `json:"filters"`
	// TimeZone is the asker's, as an IANA name: it decides what day "today" is.
	TimeZone string `json:"time_zone"`
}

// maxScopeDocuments bounds the id list a turn may carry; past it the filters
// are too broad to be worth sending as ids.
const maxScopeDocuments = 10000

type searchResponse struct {
	// Session is null when Saved is false -- see the AppendTurn failure path.
	Session   *chat.SessionInfo `json:"session"`
	Message   chat.MessageInfo  `json:"message"`
	Documents []ai.DocumentHit  `json:"documents"`
	Saved     bool              `json:"saved"`
	// Set when a research answer was cut off mid-generation; stored on the
	// assistant row so a reopened chat can still say so.
	Incomplete bool `json:"incomplete,omitempty"`
	// Why the turn could not be saved, when Saved is false.
	Detail string `json:"detail,omitempty"`
}

type searchTurn struct {
	agent ai.SearchAgent
	// opened holds the same record as session only when this request created
	// it, which is what may be taken back when the turn never lands.
	session  *core.Record
	opened   *core.Record
	ownerID  string
	runID    string
	content  string
	mode     string
	messages []ai.ChatMessage
	tools    agentTools
	// priorDocuments are earlier turns' hits, readable by id without searching
	// for them again.
	priorDocuments []ai.DocumentHit
	// contextWindow is the bound model's limit in tokens, 0 when unknown. Shown
	// to the user beside what the turn used; never enforced here.
	contextWindow int
	// resume continues a research turn whose run stopped before it answered,
	// rather than asking something new.
	resume bool
	lang   string
	// note is what the model is told beside the question; see ai.TurnNote.
	note string
}

// askedAt is the time in the asker's time zone, or the server's when the
// request names none that exists.
func askedAt(zone string) time.Time {
	now := time.Now()
	if zone = strings.TrimSpace(zone); zone == "" {
		return now
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return now
	}
	return now.In(loc)
}

func (t searchTurn) research() bool { return t.mode == chat.ModeResearch }

// agentContext names the conversation on the context, so every completion the
// loop makes reaches the provider under one cache key.
func (t searchTurn) agentContext(parent context.Context) context.Context {
	return aiprovider.WithSession(parent, t.session.Id)
}

type agentTools struct {
	tags   []string
	search ai.DocumentSearcher
	read   ai.DocumentReader
	// survey and count are nil when unavailable: no helper model for a
	// survey, no database for a count.
	survey ai.DocumentSurveyor
	count  ai.DocumentCounter
	// dense is set when the retriever has an embedding leg; the prompt is
	// worded differently for a search that crosses languages by itself.
	dense bool
	// web backs web_search and web_fetch. Nil unless a provider is bound and
	// the request asked for it. Research declares the schemas either way and
	// refuses the call; Ask AI leaves them out.
	web *websearch.Tavily
}

// buildAgentTools binds one retriever per request, shared by both closures so
// per-turn work is done once. The dense half is attached only when both an
// embedder and a chunk index exist; either one missing leaves keywords alone.
// distill hands the retriever the helper model, so a large read comes back as
// notes and a survey is offered; without it every read is excerpted text and
// no call reaches a language model.
func buildAgentTools(app core.App, rt *config.Runtime, idx *fulltext.Index, userID string, distill bool, scope []string) (agentTools, error) {
	tags, err := listAvailableTagNames(app, userID)
	if err != nil {
		return agentTools{}, err
	}
	snap := rt.Snapshot()
	retriever := &agentRetriever{app: app, idx: idx, userID: userID, scope: scope}
	if distill {
		retriever.helper = snap.SearchHelper
	}
	if embedder := snap.Embedder; embedder != nil && idx != nil && idx.ChunksReady() {
		retriever.embedQuery = embedQueryFunc(embedder)
		retriever.chunks = idx
	}
	tools := agentTools{
		tags:   tags,
		search: retriever.search,
		read:   retriever.read,
		count:  retriever.count,
		dense:  retriever.embedQuery != nil,
	}
	if retriever.helper != nil {
		tools.survey = retriever.survey
	}
	return tools, nil
}

func embedQueryFunc(embedder ai.Embedder) func(context.Context, string) ([]float32, error) {
	return func(ctx context.Context, text string) ([]float32, error) {
		result, err := embedder.Embed(ctx, []string{ai.QueryInput(embedder.Model(), text)})
		if err != nil {
			return nil, err
		}
		if len(result.Vectors) == 0 {
			return nil, fmt.Errorf("embedding the query returned no vector")
		}
		return result.Vectors[0], nil
	}
}

// prepareSearchTurn does the work both search handlers share. On failure it
// writes the response itself and reports handled; it runs before anything is
// streamed, so a failure here is still an ordinary HTTP error.
func prepareSearchTurn(app core.App, rt *config.Runtime, idx *fulltext.Index, e *core.RequestEvent) (searchTurn, bool, error) {
	req, content, runID, err := decodeSearchRequest(e)
	if err != nil {
		return searchTurn{}, true, writeBadRequest(e, err)
	}

	// ownerID is whose sidebar this conversation belongs in, so a superuser
	// resolves to its paired users record; searchUserID is whose documents the
	// search may see, where a superuser stays unscoped. Collapsing them would
	// either hide an admin's own chats or scope an admin's search to one account.
	ownerID, err := resolveOwnerUserID(app, e)
	if err != nil {
		return searchTurn{}, true, writeOwnerError(e, err)
	}
	searchUserID := ""
	if !e.HasSuperuserAuth() {
		searchUserID = e.Auth.Id
	}

	sourceID := strings.TrimSpace(req.SessionID)

	session, history, err := loadChatHistory(app, ownerID, sourceID, chat.KindSearch, "")
	if err != nil {
		return searchTurn{}, true, writeChatSessionError(e, app, err)
	}

	// A conversation stays in the mode it started in, and this is where that
	// holds rather than in the page that hides the switch: the replayed
	// transcript was produced by one mode, and the other would read that work
	// back as its own. Refused rather than corrected, since a client sending the
	// wrong mode means the two have drifted.
	mode := parseSearchMode(req.Mode)
	if session != nil {
		if stored := session.GetString("mode"); stored != "" && stored != mode {
			return searchTurn{}, true, writeErrorf(e, http.StatusConflict,
				"This chat is a %s chat and cannot change mode. Start a new chat to switch.", stored)
		}
	}

	// A research conversation is appended to a row at a time, so two runs
	// writing into one at once would interleave their threads into something no
	// provider will replay. One run per conversation, refused rather than
	// queued: the second asker is a person who can ask again.
	if session != nil && mode == chat.ModeResearch && sessionRunning(session.Id) {
		return searchTurn{}, true, writeError(e, http.StatusConflict,
			"This chat is already working on a question. Wait for it to finish, or stop it first.")
	}

	// After the session, so a continued conversation runs on the binding stored
	// with it rather than on whatever the request echoed back. Research runs on
	// its own binding; search is one round on the general model. Resolved after
	// the session too: a conversation that stored nothing means "follow
	// Settings", and the snapshot agent it would otherwise get is the general
	// model, not the research one.
	cfg := rt.Snapshot().Cfg
	requested := aiprovider.Binding{ProviderID: req.ProviderID, Model: req.Model}
	defaultProviderID, defaultModel := configuredSearchBinding(cfg, mode)
	binding := recordedBinding(conversationBinding(session, requested), defaultProviderID, defaultModel)
	snap, err := conversationSnapshot(app, rt, config.Overrides{Search: binding}, session, requested)
	if err != nil {
		return searchTurn{}, true, writeBadRequest(e, err)
	}
	agent := snap.SearchAgent
	if agent == nil {
		return searchTurn{}, true, writeError(e, http.StatusServiceUnavailable, "AI search is not configured; update Settings.")
	}

	linked := linkedDocuments(app, searchUserID, history, content)
	req.Scope = withLinked(req.Scope, linked)

	tools, err := buildAgentTools(app, rt, idx, searchUserID, true, req.Scope)
	if err != nil {
		app.Logger().Error("search list tags failed", slog.Any("error", err))
		return searchTurn{}, true, writeError(e, http.StatusInternalServerError, "Search is unavailable.")
	}
	// Research only: search mode is one round against the archive, and paying a
	// metered provider for a turn that renders a card list serves nobody.
	if req.Web && mode == chat.ModeResearch {
		tools.web = snap.WebSearch
	}

	priorDocuments := scopedHits(append(linked, searchPriorDocuments(app, searchUserID, session)...), req.Scope)

	// Last, so a failure above cannot leave an empty conversation behind, and
	// before the provider, so the agent loop runs inside the session it will be
	// stored in. Hitting the cap is a plain 409 here; once the stream has
	// started there is no status line left to say so with.
	var opened *core.Record
	if session == nil {
		created, createErr := chat.CreateSession(app, chat.NewSession{
			UserID:       ownerID,
			Kind:         chat.KindSearch,
			Mode:         mode,
			Binding:      binding,
			FirstMessage: content,
		})
		if createErr != nil {
			if errors.Is(createErr, chat.ErrTooManySessions) {
				return searchTurn{}, true, writeError(e, http.StatusConflict, tooManySessionsMessage)
			}
			app.Logger().Error("search session create failed", slog.Any("error", createErr))
			return searchTurn{}, true, writeError(e, http.StatusInternalServerError, "Search is unavailable.")
		}
		session, opened = created, created
	}
	rememberFilters(app, session, req.Filters)

	metrics.SearchRun(mode)
	note := ai.TurnNote(askedAt(req.TimeZone), len(req.Scope))
	return searchTurn{
		agent:          agent,
		session:        session,
		opened:         opened,
		ownerID:        ownerID,
		runID:          runID,
		content:        content,
		mode:           mode,
		messages:       append(history, ai.ChatMessage{Role: chat.RoleUser, Content: content + note}),
		tools:          tools,
		priorDocuments: priorDocuments,
		contextWindow:  contextWindowFor(e.Request.Context(), app, rt, snap.Cfg, binding, mode),
		resume:         req.Resume,
		lang:           i18n.FromRequest(e.Request),
		note:           note,
	}, false, nil
}

// The error is the message the 400 carries.
func decodeSearchRequest(e *core.RequestEvent) (searchRequest, string, string, error) {
	var req searchRequest
	if err := json.NewDecoder(e.Request.Body).Decode(&req); err != nil {
		return req, "", "", errors.New("Invalid request body.")
	}
	content := ""
	if !req.Resume {
		validated, err := validateChatContent(req.Content)
		if err != nil {
			return req, "", "", err
		}
		content = validated
	} else if strings.TrimSpace(req.SessionID) == "" {
		return req, "", "", errors.New("A chat to resume is required.")
	}
	runID, err := validateRunID(req.RunID)
	if err != nil {
		return req, "", "", err
	}
	if req.Scope != nil && len(req.Scope) == 0 {
		return req, "", "", errors.New("No documents match the research filters.")
	}
	if len(req.Scope) > maxScopeDocuments {
		return req, "", "", i18n.Errorf("The research filters match more than %d documents. Narrow them.", maxScopeDocuments)
	}
	if !validFilters(req.Filters) {
		return req, "", "", errors.New("Invalid request body.")
	}
	slices.Sort(req.Scope)
	return req, content, runID, nil
}

// validFilters accepts an absent value or a JSON object that fits the column.
func validFilters(raw json.RawMessage) bool {
	if raw == nil {
		return true
	}
	var object map[string]any
	return len(raw) <= chat.MaxFiltersJSONBytes && json.Unmarshal(raw, &object) == nil && object != nil
}

func scopedHits(hits []ai.DocumentHit, scope []string) []ai.DocumentHit {
	if scope == nil {
		return hits
	}
	return slices.DeleteFunc(hits, func(hit ai.DocumentHit) bool { return !inSortedScope(scope, hit.ID) })
}

func inSortedScope(scope []string, id string) bool {
	_, found := slices.BinarySearch(scope, id)
	return found
}

// rememberFilters keeps the filters a turn was sent with on its session. A
// failure costs the next visit its restored filters, not this turn its answer.
func rememberFilters(app core.App, session *core.Record, filters json.RawMessage) {
	if filters == nil {
		return
	}
	if err := chat.SetFilters(app, session, filters); err != nil {
		app.Logger().Warn("search filters not saved", slog.Any("error", err))
	}
}

// maxLinkedDocuments bounds the lookups a conversation's links cost a turn.
const maxLinkedDocuments = 50

// linkedDocuments are the documents the conversation's questions link to: the
// ones attached with @, where the run is told to start. Readable by id like an
// earlier turn's hits, once the user may read them. Newest question first, so
// the cap drops the oldest attachments.
func linkedDocuments(app documentLookup, userID string, history []ai.ChatMessage, content string) []ai.DocumentHit {
	questions := []string{content}
	for _, msg := range slices.Backward(history) {
		if msg.Role == chat.RoleUser {
			questions = append(questions, msg.Content)
		}
	}
	ids := ai.LinkedDocumentIDs(strings.Join(questions, "\n"))
	ids = ids[:min(len(ids), maxLinkedDocuments)]
	hits := make([]ai.DocumentHit, 0, len(ids))
	for _, id := range ids {
		record, err := app.FindRecordById("documents", id)
		if err != nil || !CanReadDocument(app, record, userID) {
			continue
		}
		hits = append(hits, ai.DocumentHit{
			ID:           record.Id,
			Title:        strutil.FirstNonEmpty(record.GetString("title"), "Untitled document"),
			DocumentDate: truncateDate(record.GetString("document_date")),
			Summary:      strutil.TruncateRunes(record.GetString("summary"), maxSummaryLen),
		})
	}
	return hits
}

// withLinked lets a document attached by name through whatever the filters
// keep: picking it was as deliberate as picking them. Nil stays unscoped.
func withLinked(scope []string, linked []ai.DocumentHit) []string {
	if scope == nil {
		return nil
	}
	for _, hit := range linked {
		scope = append(scope, hit.ID)
	}
	slices.Sort(scope)
	return slices.Compact(scope)
}

// searchPriorDocuments carries the earlier turns' hits: a follow-up is usually
// about what the last answer cited, so carrying them saves the model guessing a
// query to rediscover them. They are snapshots, so a document deleted or
// unshared since is dropped before an answer can link it again.
func searchPriorDocuments(app core.App, userID string, session *core.Record) []ai.DocumentHit {
	if session == nil {
		return nil
	}
	priorDocuments, err := chat.PriorHits(app, session.Id)
	if err != nil {
		// Losing the carried evidence costs a search, not the answer.
		app.Logger().Warn("search prior hits failed", slog.Any("error", err))
	}
	ids := make([]fulltext.Hit, len(priorDocuments))
	for i, hit := range priorDocuments {
		ids[i] = fulltext.Hit{ID: hit.ID}
	}
	readable, err := readableIDs(app, ids, userID)
	if err != nil {
		app.Logger().Warn("search prior hits access check failed", slog.Any("error", err))
		return nil
	}
	return slices.DeleteFunc(priorDocuments, func(hit ai.DocumentHit) bool { return !slices.Contains(readable, hit.ID) })
}

// contextWindowFor resolves how much context the bound model has, through the
// catalogue named on its provider row. Zero for every way of not knowing --
// catalogue off, provider untagged, model unlisted, host unreachable -- and a
// zero only costs the denominator on the usage line.
//
// Research only. A search turn is one round that reports no usage, and a cold
// catalogue costs a lookup this request would then hold the first SSE frame
// behind for nothing.
func contextWindowFor(ctx context.Context, app core.App, rt *config.Runtime, cfg config.Config, binding aiprovider.Binding, mode string) int {
	if mode != chat.ModeResearch {
		return 0
	}
	providerID, model := binding.ProviderID, binding.Model
	if providerID == "" || model == "" {
		providerID, model = configuredSearchBinding(cfg, mode)
	}
	provider, err := aiprovider.FindByID(app, providerID)
	if err != nil || provider == nil {
		return 0
	}
	return rt.ModelCatalog().ContextWindow(ctx, provider.Catalog, model)
}

// configuredSearchBinding is the pair a turn runs on when nothing was picked:
// the research binding for a research chat, the general one for search.
func configuredSearchBinding(cfg config.Config, mode string) (providerID, model string) {
	if mode == chat.ModeResearch {
		return cfg.ResearchBinding()
	}
	return cfg.ExtractProviderID, cfg.ExtractModel
}

// persistSearchTurn writes the pair a search turn is: one question, one answer,
// both at once once the model has replied. Research does not come through here
// -- it appends as it goes, in research.go -- so there are no steps, no usage
// and no half-turn to account for.
//
// A storage failure must not swallow the answer: the provider has already been
// paid for it, so the reply is handed over unsaved and a session this request
// opened is dropped again.
func persistSearchTurn(app core.App, t searchTurn, reply string, hits []ai.DocumentHit) searchResponse {
	session, err := chat.AppendTurn(app, t.ownerID, t.session.Id, chat.Turn{
		UserContent:      t.content,
		AssistantContent: reply,
		RunID:            t.runID,
		Documents:        hits,
		Mode:             t.mode,
	})
	if err != nil {
		app.Logger().Error("search persist failed", slog.Any("error", err))
		discardEmptySession(app, t.opened)
		return searchResponse{
			Message:   unsavedMessage(reply, hits),
			Documents: hits,
			Saved:     false,
			Detail:    i18n.T(t.lang, "This answer could not be saved, so the chat will not appear in your history."),
		}
	}

	info := chat.ToSessionInfo(session)
	return searchResponse{
		Session:   &info,
		Message:   latestAssistantMessage(app, session.Id, t.runID, reply, hits),
		Documents: hits,
		Saved:     true,
	}
}

func handleDeepSearch(app core.App, rt *config.Runtime, idx *fulltext.Index) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		turn, handled, err := prepareSearchTurn(app, rt, idx, e)
		if handled {
			return err
		}

		// Detached from the connection: this endpoint is silent until the whole
		// answer is ready, which is what a proxy read timeout hangs up on. The
		// run finishes and the turn is stored either way; only the delivery of
		// this response depends on the caller still being there.
		ctx, stopRun := startDetachedRun(e.Request.Context(), turn.ownerID, turn.runID, turn.session.Id)
		defer stopRun()

		// Non-streaming fallback for clients that cannot read SSE. Research runs
		// and stores exactly as it does with someone watching; only the report
		// differs, so the failure paths differ too -- see below.
		if turn.research() {
			recorder := &threadRecorder{app: app, turn: turn}
			result, researchErr := runResearchTurn(app, turn, turn.agentContext(ctx), recorder, nil)
			if researchErr != nil {
				// Nothing is discarded: what the run got through is stored, and
				// the turn reads as unfinished.
				return writeRunError(ctx, e, app.Logger(), "research", researchErr)
			}
			documents := result.Documents
			if documents == nil {
				documents = []ai.DocumentHit{}
			}
			response := persistResearchAnswer(app, turn, result, documents, recorder.drain())
			response.Incomplete = result.Incomplete
			return writeJSON(e, http.StatusOK, response)
		}

		reply, hits, err := turn.agent.Search(turn.agentContext(ctx), turn.messages, turn.tools.tags, turn.tools.search, ai.SearchOptions{DenseRetrieval: turn.tools.dense, PriorDocuments: turn.priorDocuments, Count: turn.tools.count})
		if err != nil {
			discardEmptySession(app, turn.opened)
			return writeRunError(ctx, e, app.Logger(), "deep search", err)
		}
		if hits == nil {
			hits = []ai.DocumentHit{}
		}

		response := persistSearchTurn(app, turn, reply, hits)
		return writeJSON(e, http.StatusOK, response)
	}
}

// searchStartedEvent is sent so a client that loses the connection knows which
// conversation to find the stored turn in.
type searchStartedEvent struct {
	Type    string           `json:"type"`
	Session chat.SessionInfo `json:"session"`
}

// searchSavedEvent closes the stream with the stored turn. Saved is false when
// the answer was produced but could not be stored, and Detail then says why.
type searchSavedEvent struct {
	Type      string            `json:"type"`
	Session   *chat.SessionInfo `json:"session"`
	Message   chat.MessageInfo  `json:"message"`
	Documents []ai.DocumentHit  `json:"documents"`
	Saved     bool              `json:"saved"`
	Detail    string            `json:"detail,omitempty"`
}

// handleSearchStream runs a search turn over SSE. Plain search has no steps to
// report but streams anyway, for the heartbeat: a response that writes nothing
// until it is finished is indistinguishable from a hung backend to a proxy.
// An unrecognised mode parses as "search", so omitting it costs a cheap search
// rather than a billed research run.
func handleSearchStream(app core.App, rt *config.Runtime, idx *fulltext.Index) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		turn, handled, err := prepareSearchTurn(app, rt, idx, e)
		if handled {
			return err
		}

		// Register before sending the session frame: recovery treats that frame
		// as proof the run started, and sending it first leaves a window where an
		// immediate poll sees running=false.
		ctx, stopRun := startDetachedRun(e.Request.Context(), turn.ownerID, turn.runID, turn.session.Id)
		defer stopRun()
		ctx = turn.agentContext(ctx)

		// Everything below is streamed, so errors are reported as events: the
		// status line has already been written by this point.
		stream := newSSEWriter(e)
		// First frame, before a single provider call: a client whose connection
		// dies mid-run has nowhere to collect the answer from if it never learnt
		// the session id, which is the case on a new chat's first question.
		started := chat.ToSessionInfo(turn.session)
		stream.Send(searchStartedEvent{Type: "session", Session: started})
		// Every model completion is a silent gap on this connection, and the
		// first one comes before any step event. On the request context, not the
		// run's: there is nothing to keep warm once nobody is listening.
		stopHeartbeat := stream.Heartbeat(e.Request.Context())
		defer stopHeartbeat()

		// Detached from the connection, so a dropped socket costs the view of the
		// run and not the already-paid-for answer, which is stored either way.
		// Deliberate cancellation comes through /search/cancel instead.
		//
		// The two modes part company here and do not meet again: research keeps
		// its conversation and stores it a row at a time (research.go), search
		// answers once and stores the pair.
		if turn.research() {
			return streamResearchTurn(app, turn, ctx, stream)
		}

		reply, hits, err := turn.agent.Search(ctx, turn.messages, turn.tools.tags, turn.tools.search, ai.SearchOptions{DenseRetrieval: turn.tools.dense, PriorDocuments: turn.priorDocuments, Count: turn.tools.count})
		if err != nil {
			// The conversation this request opened never got a turn.
			discardEmptySession(app, turn.opened)
			if runErr := ctx.Err(); runErr != nil {
				// The run itself was stopped, out of budget or cancelled. Not the
				// client merely hanging up, which does not reach here.
				app.Logger().Info("search run stopped", slog.Any("error", runErr))
				// A cancel the viewer asked for needs no explanation, but a
				// run out of budget would otherwise end as a bare EOF.
				if errors.Is(runErr, context.DeadlineExceeded) {
					stream.Send(ai.ResearchEvent{Type: "error", Message: i18n.T(turn.lang, runTooLongMessage)})
				}
				stream.Send(ai.ResearchEvent{Type: "done"})
				return nil
			}
			app.Logger().Error("search run failed", slog.Any("error", err))
			stream.Send(ai.ResearchEvent{Type: "error", Message: ai.ProviderErrorMessage(err)})
			stream.Send(ai.ResearchEvent{Type: "done"})
			return nil
		}

		documents := hits
		if documents == nil {
			documents = []ai.DocumentHit{}
		}
		result := ai.ResearchResult{Reply: reply, Documents: documents}

		// Stored before anything is written, and unconditionally: a write to a
		// half-closed connection can block until the kernel gives up, and that
		// must never sit between a finished answer and the save that keeps it.
		saved := persistSearchTurn(app, turn, result.Reply, documents)

		stream.Send(ai.ResearchEvent{Type: "documents", Documents: documents})
		// The whole answer follows the deltas: those are a live preview, this is
		// the citation-checked text. Incomplete says whether a generation that
		// outran the timeout was kept short, so the client can say so.
		stream.Send(ai.ResearchEvent{
			Type:       "message",
			Content:    result.Reply,
			Incomplete: result.Incomplete,
		})
		// This makes the conversation resumable, not the answer visible; that
		// arrived above.
		stream.Send(searchSavedEvent{
			Type:      "saved",
			Session:   saved.Session,
			Message:   saved.Message,
			Documents: saved.Documents,
			Saved:     saved.Saved,
			Detail:    saved.Detail,
		})
		stream.Send(ai.ResearchEvent{Type: "done"})
		return nil
	}
}

type searchCancelRequest struct {
	RunID string `json:"run_id"`
	// SessionID stops every run on a conversation instead, for a page that
	// reloaded mid-run. Ignored when RunID is set.
	SessionID string `json:"session_id"`
}

// handleSearchCancel exists because runs do not die with their connection: a
// closed socket looks the same whether the user pressed Cancel or their wifi
// dropped, so stopping is said out loud. An id that is not running answers 200
// all the same, since a run that finished mid-cancel is not a client error.
func handleSearchCancel(app core.App) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		var req searchCancelRequest
		if err := json.NewDecoder(e.Request.Body).Decode(&req); err != nil {
			return writeError(e, http.StatusBadRequest, "Invalid request body.")
		}
		ownerID, err := resolveOwnerUserID(app, e)
		if err != nil {
			return writeOwnerError(e, err)
		}
		// Scoped to the owner inside cancelSearchRun, so a guessed id from
		// another account finds nothing.
		if runID := strings.TrimSpace(req.RunID); runID != "" {
			return writeJSON(e, http.StatusOK, map[string]bool{"stopped": cancelSearchRun(ownerID, runID)})
		}
		// The registry has no owners, so the ownership check happens here, on
		// the session record, before anything is stopped.
		sessionID := strings.TrimSpace(req.SessionID)
		if _, err := chat.FindOwnedSession(app, ownerID, sessionID); err != nil {
			if errors.Is(err, chat.ErrNotFound) {
				return writeJSON(e, http.StatusOK, map[string]bool{"stopped": false})
			}
			return writeError(e, http.StatusInternalServerError, "Failed to cancel the run.")
		}
		return writeJSON(e, http.StatusOK, map[string]bool{"stopped": cancelSessionRuns(sessionID)})
	}
}

// userID scopes the list to that owner; empty lists every tag (superusers).
func listAvailableTagNames(app core.App, userID string) ([]string, error) {
	return listNames(app, "tags", "", userID, maxAvailableTagNames)
}

type recordFilter interface {
	FindRecordsByFilter(collectionModelOrIdentifier any, filter string, sort string, limit int, offset int, params ...dbx.Params) ([]*core.Record, error)
}

// listNames lists up to limit of collection's names, sorted, only userID's when
// set; a limit of 0 is all of them. fieldID narrows an options listing to one
// field.
func listNames(app recordFilter, collection, fieldID, userID string, limit int) ([]string, error) {
	var filters []string
	params := dbx.Params{}
	if fieldID != "" {
		filters = append(filters, "field = {:field}")
		params["field"] = fieldID
	}
	if userID != "" {
		filters = append(filters, "user = {:userId}")
		params["userId"] = userID
	}
	records, err := app.FindRecordsByFilter(collection, strings.Join(filters, " && "), "name", limit, 0, params)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", collection, err)
	}
	names := make([]string, 0, len(records))
	for _, record := range records {
		if name := strings.TrimSpace(record.GetString("name")); name != "" {
			names = append(names, name)
		}
	}
	return names, nil
}
