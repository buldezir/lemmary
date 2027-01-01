package appapi

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"

	"lemmary/backend/internal/ai"
	"lemmary/backend/internal/fulltext"
	"lemmary/backend/internal/models"
	"lemmary/backend/internal/retrieval"
	"lemmary/backend/internal/strutil"
)

const (
	maxSummaryLen  = 300
	maxSnippetLen  = 220
	snippetContext = 80
)

// agentRetriever is one per request, shared by the search and read closures so
// the per-turn work is paid for once. The dense fields are nil until an
// embedding provider is configured, and a failure on that path is logged and
// dropped: answering from keywords alone beats erroring out.
type agentRetriever struct {
	app    retrieverApp
	idx    *fulltext.Index
	userID string
	// scope, when set, is every document this turn may reach: what the page's
	// filters matched, sorted. Nil is the whole library.
	scope []string

	embedQuery func(ctx context.Context, text string) ([]float32, error)
	chunks     retrieval.ChunkSearcher
	// helper is nil when every read is passed through as text.
	helper ai.Helper

	// vectors memoizes this turn's query embeddings: a run repeats the same
	// phrase across searches and reads.
	mu              sync.Mutex
	vectors         map[string][]float32
	sharedDocs      []string
	sharedOwners    []string
	sharedLibraries []string
	sharedLoaded    bool
}

// loadShares runs once per retriever: a run issues many chunk queries and the
// shares do not change meaningfully within one.
func (r *agentRetriever) loadShares() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.sharedLoaded {
		return nil
	}
	docs, owners, libraries, err := SharedWith(r.app, r.userID)
	if err != nil {
		return err
	}
	r.sharedDocs, r.sharedOwners, r.sharedLibraries, r.sharedLoaded = docs, owners, libraries, true
	return nil
}

func (r *agentRetriever) inScope(ids []string) []string {
	if r.scope == nil {
		return ids
	}
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return !inSortedScope(r.scope, id) })
}

// nameScope is whose tags, types and correspondents a filter name may resolve
// to: the caller's, and those of accounts sharing documents with them, which
// is whose entities a shared document carries. Nil is unscoped.
func (r *agentRetriever) nameScope() ([]string, error) {
	if r.userID == "" {
		return nil, nil
	}
	if err := r.loadShares(); err != nil {
		return nil, err
	}
	return append([]string{r.userID}, r.sharedOwners...), nil
}

type retrieverApp interface {
	documentLookup
	Logger() *slog.Logger
	FindRecordsByFilter(
		collectionModelOrIdentifier any,
		filter string,
		sort string,
		limit int,
		offset int,
		params ...dbx.Params,
	) ([]*core.Record, error)
}

// maxSearchDocuments is the only bound on one agent search, set by what a hit
// costs (a record read plus a share of the passage budget) rather than by the
// model. Recall past it is the next search's job.
const maxSearchDocuments = 60

// denseCandidateFactor is how many chunks the dense leg asks for per document:
// the best chunks of the archive can easily all belong to one file, so a chunk
// budget the size of the document budget returns one document.
const denseCandidateFactor = 4

// maxPreFilterIDs is the largest id list sent to the chunk index as a
// pre-filter. Past it the filters are applied to the dense result instead: a
// disjunction of thousands of terms costs more than the search it guards.
const maxPreFilterIDs = 1024

// focusExcerptBytes is how much of a document a read returns. A
// passage-selection size, not a guess at a context window: it is what makes
// "the relevant parts" a handful of passages rather than the document again.
const focusExcerptBytes = 12000

func (r *agentRetriever) search(ctx context.Context, args ai.SearchDocumentsArgs) ([]ai.DocumentHit, error) {
	ftQuery, unresolved, err := r.resolveFilters(args)
	if err != nil {
		return nil, err
	}
	if len(unresolved) > 0 {
		return nil, r.unresolvedError(args, ftQuery, unresolved)
	}
	query := ftQuery.Text
	if query == "" {
		return r.listHits(ctx, ftQuery)
	}
	if r.idx == nil || !r.idx.Ready() {
		return nil, fmt.Errorf("search index is not ready")
	}

	cands, err := r.candidates(ctx, ftQuery, query, maxSearchDocuments)
	if err != nil {
		return nil, err
	}

	// Hydration drops documents deleted or changed hands since indexing, so
	// the candidates are walked until maxSearchDocuments survive rather than
	// cut to that many first: a stale entry would shorten the list.
	want := min(len(cands.fused), maxSearchDocuments)
	// One chunk-level search for the whole result list, so each hit can quote
	// the passage that matched rather than the top of the document.
	lexicalChunks := r.chunkTextHits(ctx, query, retrieval.IDs(cands.fused), 2*maxSearchDocuments)

	hits := make([]ai.DocumentHit, 0, want)
	for _, item := range cands.fused {
		if len(hits) == maxSearchDocuments {
			break
		}
		hit, ok := r.hydrate(item.ID, cands.lexical[item.ID], cands.denseChunks[item.ID], lexicalChunks[item.ID], query, retrieval.PassageBudgetAt(len(hits)))
		if !ok {
			continue
		}
		hits = append(hits, hit)
	}

	// embedded says whether the question reached a vector, which is not the
	// same as dense finding something; the two cases need different fixing.
	r.app.Logger().Info("deep search retrieval",
		"lexical", len(cands.lexical),
		"dense", cands.dense,
		"fused", len(hits),
		"embedded", r.embeddedQuery(query),
	)
	return hits, nil
}

func (r *agentRetriever) listHits(ctx context.Context, ftQuery fulltext.Query) ([]ai.DocumentHit, error) {
	ids, _, err := r.filtered(ctx, ftQuery, maxSearchDocuments)
	if err != nil {
		return nil, err
	}
	hits := make([]ai.DocumentHit, 0, len(ids))
	for _, id := range ids {
		if hit, ok := r.hydrate(id, fulltext.Hit{}, nil, nil, "", 0); ok {
			hits = append(hits, hit)
		}
	}
	return hits, nil
}

// unresolved lists the names that matched nothing, which callers treat as
// "matches no document": a misspelt tag must not widen a search to the archive.
func (r *agentRetriever) resolveFilters(args ai.SearchDocumentsArgs) (fulltext.Query, []string, error) {
	// args.Limit is decoded for schema compatibility and then ignored: fusion
	// can only reorder what it was given, so the index is asked for a page.
	ftQuery := fulltext.Query{
		Text:   strings.TrimSpace(args.Query),
		UserID: r.userID,
		// The agent's query is a guess, not a filter the user typed, so this
		// is the one caller that relaxes matching.
		Relaxed:  true,
		IDs:      r.scope,
		DateFrom: strings.TrimSpace(args.DateFrom),
		DateTo:   strings.TrimSpace(args.DateTo),
		Undated:  args.Undated,
		Limit:    fulltext.MaxSearchLimit,
	}
	if ftQuery.Undated {
		ftQuery.DateFrom, ftQuery.DateTo = "", ""
	}
	var unresolved []string
	typeName := strings.TrimSpace(args.DocumentType)
	corrName := strings.TrimSpace(args.Correspondent)
	tagNames := normalizeTagNames(args.Tags)
	var nameScope []string
	if typeName != "" || corrName != "" || len(tagNames) > 0 {
		var err error
		nameScope, err = r.nameScope()
		if err != nil {
			return ftQuery, nil, err
		}
	}

	if typeName != "" {
		typeIDs, err := findOptionIDs(r.app, models.DocumentTypeFieldID, typeName, nameScope)
		if err != nil {
			return ftQuery, nil, err
		}
		if len(typeIDs) == 0 {
			unresolved = append(unresolved, "document_type: "+typeName)
		}
		ftQuery.DocumentTypeIDs = typeIDs
	}

	if corrName != "" {
		corrIDs, err := findOptionIDs(r.app, models.CorrespondentFieldID, corrName, nameScope)
		if err != nil {
			return ftQuery, nil, err
		}
		if len(corrIDs) == 0 {
			unresolved = append(unresolved, "correspondent: "+corrName)
		}
		ftQuery.CorrespondentIDs = corrIDs
	}

	if len(tagNames) > 0 {
		tagIDs, err := findTagIDsByNames(r.app, tagNames, nameScope)
		if err != nil {
			return ftQuery, nil, err
		}
		if len(tagIDs) == 0 {
			unresolved = append(unresolved, "tags: "+strings.Join(tagNames, ", "))
		}
		ftQuery.TagIDs = tagIDs
	}
	return ftQuery, unresolved, nil
}

type candidateSet struct {
	fused       []retrieval.Ranked
	lexical     map[string]fulltext.Hit
	denseChunks map[string][]retrieval.ChunkHit
	dense       int
}

// candidates runs both legs and fuses them. want is how many documents the
// caller means to keep, not how many chunks the dense leg asks for.
func (r *agentRetriever) candidates(ctx context.Context, ftQuery fulltext.Query, query string, want int) (candidateSet, error) {
	copies, err := r.possibleDuplicates(ctx)
	if err != nil {
		return candidateSet{}, err
	}
	if ftQuery.ExcludeIDs, err = r.redundantCopies(copies, ftQuery); err != nil {
		return candidateSet{}, err
	}
	result, err := r.idx.Search(ftQuery)
	if err != nil {
		return candidateSet{}, fmt.Errorf("search documents: %w", err)
	}

	lexical := make([]retrieval.Ranked, 0, len(result.Hits))
	byID := make(map[string]fulltext.Hit, len(result.Hits))
	for _, hit := range result.Hits {
		lexical = append(lexical, retrieval.Ranked{ID: hit.ID, Score: hit.Score})
		byID[hit.ID] = hit
	}

	// Dense finds documents that say the same thing in other words, and in
	// other languages. Nil until configured; fusion then has one list.
	var dense []retrieval.Ranked
	var denseChunks map[string][]retrieval.ChunkHit
	if chunkHits := r.searchChunks(ctx, ftQuery, query, query, want*denseCandidateFactor); len(chunkHits) > 0 {
		dense, denseChunks = retrieval.GroupChunks(chunkHits, retrieval.MaxPassagesPerDocument)
	}

	fused := retrieval.RRF(lexical, dense)
	// What only the dense leg found has not been checked against its original.
	found := retrieval.IDs(fused)
	return candidateSet{
		fused: slices.DeleteFunc(fused, func(item retrieval.Ranked) bool {
			original, isCopy := copies[item.ID]
			return isCopy && slices.Contains(found, original)
		}),
		lexical:     byID,
		denseChunks: denseChunks,
		dense:       len(dense),
	}, nil
}

// searchChunks runs the dense leg, fused with a passage keyword match on text
// unless that is empty. Any failure returns nothing, and the caller carries on
// with the lexical list alone.
func (r *agentRetriever) searchChunks(ctx context.Context, ftQuery fulltext.Query, query, text string, k int) []retrieval.ChunkHit {
	if r.chunks == nil || r.embedQuery == nil {
		return nil
	}
	vector, err := r.queryVector(ctx, query)
	if err != nil || len(vector) == 0 {
		return nil
	}

	// The chunk index carries only ownership, so document filters are resolved
	// here and handed down as ids: a pre-filter while the list is small enough
	// to send, a post-filter otherwise. Skipped entirely on error, since a dense
	// list ignoring a tag filter would answer from the excluded documents.
	var eligible []string
	postFilter := false
	excluded := ftQuery.ExcludeIDs
	ftQuery.ExcludeIDs = nil
	if fulltext.HasDocumentFilters(ftQuery) {
		// A scope always goes down whole: a post-filter over the library's top
		// passages would miss most of a scope of a few thousand documents.
		// ponytail: up to maxScopeDocuments terms in one filter; batch the
		// chunk query if a filter that wide proves slow.
		ids, complete, err := r.idx.EligibleIDs(ftQuery, max(maxPreFilterIDs, len(ftQuery.IDs)))
		switch {
		case err != nil:
			r.app.Logger().Warn("deep search filter resolution failed", slog.Any("error", err))
			return nil
		case complete && len(ids) == 0:
			return nil
		case complete:
			eligible = ids
		default:
			postFilter = true
		}
	}

	if err := r.loadShares(); err != nil {
		r.logChunkFailure(err)
		return nil
	}
	hits, err := r.chunks.SearchChunks(ctx, retrieval.ChunkQuery{
		Vector:             vector,
		Text:               text,
		UserID:             r.userID,
		SharedDocumentIDs:  r.sharedDocs,
		SharedOwnerIDs:     r.sharedLibraries,
		DocumentIDs:        eligible,
		ExcludeDocumentIDs: excluded,
		K:                  k,
	})
	if err != nil {
		r.logChunkFailure(err)
		return nil
	}
	if postFilter {
		hits = r.keepEligible(ftQuery, hits)
	}
	return hits
}

// chunkTextHits is a second query rather than a reuse of the dense list: the
// two answer different questions, which documents are about this and which
// sentences say it.
func (r *agentRetriever) chunkTextHits(ctx context.Context, query string, ids []string, max int) map[string][]retrieval.ChunkHit {
	if r.chunks == nil || len(ids) == 0 || max <= 0 {
		return nil
	}
	if len(ids) > max {
		ids = ids[:max]
	}
	if err := r.loadShares(); err != nil {
		r.logChunkFailure(err)
		return nil
	}
	hits, err := r.chunks.SearchChunks(ctx, retrieval.ChunkQuery{
		Text:              query,
		UserID:            r.userID,
		SharedDocumentIDs: r.sharedDocs,
		SharedOwnerIDs:    r.sharedLibraries,
		DocumentIDs:       ids,
		K:                 len(ids) * retrieval.MaxPassagesPerDocument,
	})
	if err != nil {
		r.logChunkFailure(err)
		return nil
	}
	_, byDoc := retrieval.GroupChunks(hits, retrieval.MaxPassagesPerDocument)
	return byDoc
}

// keepEligible is only reached when there were too many eligible documents to
// send as a pre-filter.
func (r *agentRetriever) keepEligible(ftQuery fulltext.Query, hits []retrieval.ChunkHit) []retrieval.ChunkHit {
	ids := make([]string, 0, len(hits))
	seen := map[string]struct{}{}
	for _, hit := range hits {
		if _, ok := seen[hit.DocumentID]; ok {
			continue
		}
		seen[hit.DocumentID] = struct{}{}
		ids = append(ids, hit.DocumentID)
	}
	allowed, err := r.idx.KeepEligible(ftQuery, ids)
	if err != nil {
		r.app.Logger().Warn("deep search filter check failed", slog.Any("error", err))
		return nil
	}
	keep := make(map[string]struct{}, len(allowed))
	for _, id := range allowed {
		keep[id] = struct{}{}
	}
	out := make([]retrieval.ChunkHit, 0, len(hits))
	for _, hit := range hits {
		if _, ok := keep[hit.DocumentID]; ok {
			out = append(out, hit)
		}
	}
	return out
}

// queryVector embeds a string once per turn; see the vectors field.
func (r *agentRetriever) queryVector(ctx context.Context, text string) ([]float32, error) {
	if r.embedQuery == nil {
		return nil, nil
	}
	r.mu.Lock()
	cached, ok := r.vectors[text]
	r.mu.Unlock()
	if ok {
		return cached, nil
	}

	vector, err := r.embedQuery(ctx, text)
	if err != nil {
		r.app.Logger().Warn("deep search query embedding failed", slog.Any("error", err))
		return nil, err
	}
	r.mu.Lock()
	if r.vectors == nil {
		r.vectors = map[string][]float32{}
	}
	r.vectors[text] = vector
	r.mu.Unlock()
	return vector, nil
}

func (r *agentRetriever) embeddedQuery(text string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.vectors[text]) > 0
}

// A dimension mismatch is louder than the rest: the index and the configured
// model disagree, which no retry fixes and which silently halves retrieval.
func (r *agentRetriever) logChunkFailure(err error) {
	if errors.Is(err, fulltext.ErrVectorDims) {
		r.app.Logger().Error("deep search chunk index is built for other dimensions", slog.Any("error", err))
		return
	}
	r.app.Logger().Warn("deep search chunk search failed", slog.Any("error", err))
}

func (r *agentRetriever) hydrate(
	id string,
	lexical fulltext.Hit,
	dense, lexicalChunks []retrieval.ChunkHit,
	query string,
	passageBudget int,
) (ai.DocumentHit, bool) {
	record, err := r.app.FindRecordById("documents", id)
	if err != nil {
		return ai.DocumentHit{}, false
	}
	if !CanReadDocument(r.app, record, r.userID) {
		return ai.DocumentHit{}, false
	}

	ocrText := record.GetString("ocr_text")
	passages := documentPassages(id, ocrText, query, dense, lexicalChunks, lexical.OCRFragments, passageBudget)

	hit := ai.DocumentHit{
		ID:           record.Id,
		Title:        strutil.FirstNonEmpty(record.GetString("title"), "Untitled document"),
		DocumentDate: truncateDate(record.GetString("document_date")),
		Summary:      strutil.TruncateRunes(record.GetString("summary"), maxSummaryLen),
		Passages:     toolPassages(passages),
	}

	// The snippet stays filled whatever the passages did: the stored turn
	// and the result card want one line.
	switch {
	case len(passages) > 0:
		hit.OCRSnippet = strutil.TruncateRunes(passages[0].Text, maxSnippetLen)
	case lexical.OCRSnippet != "":
		hit.OCRSnippet = lexical.OCRSnippet
	default:
		hit.OCRSnippet = ocrSnippet(ocrText, query)
	}

	hit.DocumentType = optionName(r.app, record.Id, models.DocumentTypeFieldID)
	hit.Correspondent = optionName(r.app, record.Id, models.CorrespondentFieldID)
	hit.Tags = documentTagNames(r.app, record)
	hit.Fields = fieldValuesByName(r.app, record)
	return hit, true
}

// documentPassages tries three lexical sources in order of how well each can
// point at the match: chunk hits (offsets, narrowed to the matching sentence),
// then windows cut from the raw text, then the Bleve highlight, the only one
// that can locate a fuzzy match the text does not literally spell.
func documentPassages(
	documentID, ocrText, query string,
	dense, chunkHits []retrieval.ChunkHit,
	fragments []string,
	budget int,
) []retrieval.Passage {
	lexical := retrieval.Narrow(ocrText, query, chunkHits)
	if len(lexical) == 0 {
		lexical = retrieval.LexicalChunks(documentID, ocrText, query, retrieval.MaxPassagesPerDocument)
	}
	if len(lexical) == 0 {
		lexical = fragmentChunks(documentID, fragments)
	}
	return retrieval.SelectPassages(ocrText, dense, lexical, budget)
}

// fragmentChunks adapts Bleve highlight fragments to chunk hits. A fragment is
// formatted text, not a slice, so it has no offsets and is quoted as it came.
func fragmentChunks(documentID string, fragments []string) []retrieval.ChunkHit {
	hits := make([]retrieval.ChunkHit, 0, len(fragments))
	for i, fragment := range fragments {
		if strings.TrimSpace(fragment) == "" {
			continue
		}
		hits = append(hits, retrieval.ChunkHit{
			DocumentID: documentID,
			// Negative, so a fragment can never collide with a real chunk
			// ordinal when the two lists are fused.
			Ord:   -1 - i,
			Score: 1 / float64(i+1),
			Text:  fragment,
		})
	}
	return hits
}

func toolPassages(passages []retrieval.Passage) []ai.Passage {
	if len(passages) == 0 {
		return nil
	}
	out := make([]ai.Passage, 0, len(passages))
	for _, p := range passages {
		out = append(out, ai.Passage{Page: p.Page, Text: p.Text})
	}
	return out
}

// optionName is the name of the option a document's option field points at.
func optionName(app documentLookup, docID, fieldID string) string {
	value, err := app.FindFirstRecordByFilter(models.CustomFieldValuesCollection,
		"document = {:document} && field = {:field}", dbx.Params{"document": docID, "field": fieldID})
	if err != nil {
		return ""
	}
	return relatedName(app, models.CustomFieldOptionsCollection, value.GetString("option"))
}

func relatedName(app documentLookup, collection, id string) string {
	if strings.TrimSpace(id) == "" {
		return ""
	}
	record, err := app.FindRecordById(collection, id)
	if err != nil {
		return ""
	}
	return record.GetString("name")
}

// fieldValuesByName is what the model needs to see of a document the index
// matched by a field value: without it that hit has no evidence.
func fieldValuesByName(app documentLookup, record *core.Record) map[string]any {
	app.ExpandRecord(record, []string{fieldValuesExpand, fieldValuesVia + ".field", fieldValuesVia + ".choice"}, nil)
	return expandedFieldValues(record)
}

func documentTagNames(app documentLookup, record *core.Record) []string {
	names := []string{}
	for _, tagID := range record.GetStringSlice("tags") {
		if tagID == "" {
			continue
		}
		tagRec, err := app.FindRecordById("tags", tagID)
		if err != nil {
			continue
		}
		if name := strings.TrimSpace(tagRec.GetString("name")); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// read backs the agent's read_documents tool. With a helper model bound, a
// large read is distilled to notes and quotes; a small read passes through as
// excerpts, because for a needle question the exact wording is the point.
func (r *agentRetriever) read(ctx context.Context, req ai.ReadRequest) ([]ai.DocumentContent, error) {
	req.IDs = r.inScope(req.IDs)
	if r.helper == nil {
		return readUserDocuments(r.app, r.userID, req, r.focusRanker(ctx), focusExcerptBytes)
	}
	docs, err := readUserDocuments(r.app, r.userID, req, r.focusRanker(ctx), helperInputBytes)
	if err != nil {
		return nil, err
	}
	if !shouldDistill(docs) {
		return trimToExcerpts(r.app, r.userID, req, r.focusRanker(ctx), docs), nil
	}
	question := strutil.FirstNonEmpty(strings.TrimSpace(req.Focus), strings.TrimSpace(req.Question))
	return r.distillDocuments(ctx, question, nil, docs), nil
}

// trimToExcerpts brings documents read at the helper's cap back to the agent's
// own, so a passthrough read cannot carry a whole document into the chat.
func trimToExcerpts(app documentLookup, userID string, req ai.ReadRequest, rank focusRanker, docs []ai.DocumentContent) []ai.DocumentContent {
	needsTrim := false
	for _, doc := range docs {
		if len(doc.Text) > focusExcerptBytes {
			needsTrim = true
			break
		}
	}
	if !needsTrim {
		return docs
	}
	trimmed, err := readUserDocuments(app, userID, req, rank, focusExcerptBytes)
	if err != nil {
		return docs
	}
	return trimmed
}

// focusChunkK only has to be comfortably more passages than an excerpt fits.
const focusChunkK = 40

// focusRanker ranks one document's stored chunks by meaning and keyword at
// once. Nil without a chunk index, and nil in effect when a document has no
// usable chunks; the caller then falls back to term overlap over the text.
func (r *agentRetriever) focusRanker(ctx context.Context) focusRanker {
	if r.chunks == nil {
		return nil
	}
	return func(documentID, ocrText, focus string) ([]retrieval.Window, []retrieval.Ranked) {
		// A failed embedding is not fatal: the same call with no vector is a
		// keyword search, still better than windows cut by byte count.
		vector, _ := r.queryVector(ctx, focus)
		if err := r.loadShares(); err != nil {
			r.logChunkFailure(err)
			return nil, nil
		}
		hits, err := r.chunks.SearchChunks(ctx, retrieval.ChunkQuery{
			Vector:            vector,
			Text:              focus,
			UserID:            r.userID,
			SharedDocumentIDs: r.sharedDocs,
			SharedOwnerIDs:    r.sharedLibraries,
			DocumentIDs:       []string{documentID},
			K:                 focusChunkK,
		})
		if err != nil {
			r.logChunkFailure(err)
			return nil, nil
		}

		windows := make([]retrieval.Window, 0, len(hits))
		ranked := make([]retrieval.Ranked, 0, len(hits))
		for _, hit := range hits {
			// Offsets that no longer fit the text chunked an older revision.
			// Dropped rather than clamped.
			if hit.StartByte < 0 || hit.EndByte <= hit.StartByte || hit.EndByte > len(ocrText) {
				continue
			}
			windows = append(windows, retrieval.Window{
				Ord:       hit.Ord,
				Page:      hit.Page,
				StartByte: hit.StartByte,
				EndByte:   hit.EndByte,
			})
			ranked = append(ranked, retrieval.Ranked{ID: strconv.Itoa(hit.Ord), Score: hit.Score})
		}
		if len(windows) == 0 {
			return nil, nil
		}
		return windows, ranked
	}
}

type focusRanker func(documentID, ocrText, focus string) ([]retrieval.Window, []retrieval.Ranked)

// readUserDocuments returns text for documents the caller owns. A document
// longer than excerptBytes comes back as its head plus the passages most
// relevant to the focus, gaps marked; the user's question stands in for an
// absent focus, and the document says so in FocusUsed. A run that outgrows the
// model is a provider error, not something truncated here.
func readUserDocuments(app documentLookup, userID string, req ai.ReadRequest, rank focusRanker, excerptBytes int) ([]ai.DocumentContent, error) {
	if len(req.IDs) == 0 {
		return []ai.DocumentContent{}, nil
	}
	focus := strings.TrimSpace(req.Focus)
	focusUsed := ""
	if focus == "" {
		focus = strings.TrimSpace(req.Question)
		focusUsed = focus
	}

	docs := make([]ai.DocumentContent, 0, len(req.IDs))
	for _, id := range req.IDs {
		record, err := app.FindRecordById("documents", id)
		if err != nil {
			continue
		}
		// Re-check access per record: this is the boundary that has to hold.
		if !CanReadDocument(app, record, userID) {
			continue
		}

		// The raw column, never a trimmed copy: every stored byte offset is
		// measured from byte 0 of documents.ocr_text as stored, so trimming the
		// leading whitespace here would shift a focused read off its passage.
		full := record.GetString("ocr_text")

		doc := ai.DocumentContent{
			ID:            record.Id,
			Title:         strutil.FirstNonEmpty(record.GetString("title"), "Untitled document"),
			DocumentDate:  truncateDate(record.GetString("document_date")),
			DocumentType:  optionName(app, record.Id, models.DocumentTypeFieldID),
			Correspondent: optionName(app, record.Id, models.CorrespondentFieldID),
			Tags:          documentTagNames(app, record),
			Fields:        fieldValuesByName(app, record),
		}

		if len(full) > excerptBytes {
			text, omitted := excerptDocument(record.Id, full, focus, rank, excerptBytes)
			doc.Text = text
			doc.Excerpted = true
			doc.PassagesOmitted = omitted
			doc.FocusUsed = focusUsed
		} else {
			doc.Text = full
		}

		docs = append(docs, doc)
	}
	return docs, nil
}

// excerptDocument with an empty focus has nothing to rank by and returns the
// head alone, gap marked.
func excerptDocument(documentID, full, focus string, rank focusRanker, budget int) (string, int) {
	var windows []retrieval.Window
	var ranked []retrieval.Ranked
	if focus != "" && rank != nil {
		windows, ranked = rank(documentID, full, focus)
	}
	if len(windows) == 0 {
		// No chunk index, or none of its offsets still fit the text.
		windows = retrieval.Windows(full, nil)
		ranked = retrieval.TermOverlap(full, windows, focus)
	}
	return retrieval.Excerpt(full, windows, ranked, budget)
}

// findOptionIDs is the options of fieldID whose name contains name or, when
// none does, every word of it: "Telekom Bonn" finds "Telekom Deutschland, Bonn".
func findOptionIDs(app retrieverApp, fieldID, name string, userIDs []string) ([]string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return nil, nil
	}
	params := dbx.Params{"field": fieldID}
	records, err := app.FindRecordsByFilter(models.CustomFieldOptionsCollection, scopeToUsers("field = {:field}", params, userIDs), "name", 0, 0, params)
	if err != nil {
		return nil, fmt.Errorf("lookup %s options: %w", fieldID, err)
	}
	words := nameTokens(name)
	var literal, byWords []string
	for _, record := range records {
		option := strings.ToLower(record.GetString("name"))
		if strings.Contains(option, name) {
			literal = append(literal, record.Id)
		} else if containsTokens(nameTokens(option), words) {
			byWords = append(byWords, record.Id)
		}
	}
	if len(literal) > 0 {
		return literal, nil
	}
	return byWords, nil
}

func nameTokens(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// minPartialTokenRunes is the shortest word that may match inside a longer one:
// the "e" and "on" of "E.ON" are inside almost every name.
const minPartialTokenRunes = 4

func containsTokens(have, want []string) bool {
	for _, w := range want {
		whole := utf8.RuneCountInString(w) < minPartialTokenRunes && !strutil.HasCJK(w)
		if !slices.ContainsFunc(have, func(h string) bool { return h == w || (!whole && strings.Contains(h, w)) }) {
			return false
		}
	}
	return len(want) > 0
}

// maxListedNames bounds the names a filter that matched nothing answers with.
const maxListedNames = 150

// unresolvedError names the filters that matched nothing and the names closest
// to them.
func (r *agentRetriever) unresolvedError(args ai.SearchDocumentsArgs, ftQuery fulltext.Query, unresolved []string) error {
	names, err := r.closestNames(args, ftQuery)
	if err != nil {
		return err
	}
	return fmt.Errorf("no such filter value (%s), so nothing was searched; drop the filter or use an existing name. %s", strings.Join(unresolved, "; "), names)
}

// closestNames lists, for each filter of args that ftQuery resolved to nothing,
// the caller's own names closest to it. Not those of accounts sharing with the
// caller, which nameScope also resolves: one shared document would list its
// owner's every correspondent.
func (r *agentRetriever) closestNames(args ai.SearchDocumentsArgs, ftQuery fulltext.Query) (string, error) {
	var lists []string
	for _, f := range []struct {
		collection, fieldID, label, asked string
		found                             []string
	}{
		{models.CustomFieldOptionsCollection, models.DocumentTypeFieldID, "document types", args.DocumentType, ftQuery.DocumentTypeIDs},
		{models.CustomFieldOptionsCollection, models.CorrespondentFieldID, "correspondents", args.Correspondent, ftQuery.CorrespondentIDs},
		{"tags", "", "tags", strings.Join(args.Tags, " "), ftQuery.TagIDs},
	} {
		if strings.TrimSpace(f.asked) == "" || len(f.found) > 0 {
			continue
		}
		names, err := listNames(r.app, f.collection, f.fieldID, r.userID, 0)
		if err != nil {
			return "", err
		}
		sortByLikeness(names, f.asked)
		switch {
		case len(names) == 0:
			lists = append(lists, fmt.Sprintf("There are no %s.", f.label))
		case len(names) > maxListedNames:
			lists = append(lists, fmt.Sprintf("The %d closest of %d existing %s: %s.", maxListedNames, len(names), f.label, strings.Join(names[:maxListedNames], " | ")))
		default:
			lists = append(lists, fmt.Sprintf("Existing %s: %s.", f.label, strings.Join(names, " | ")))
		}
	}
	if len(r.sharedOwners) > 0 {
		lists = append(lists, "Names used only on documents shared with the user are not listed.")
	}
	return strings.Join(lists, " "), nil
}

// sortByLikeness puts the names sharing most letter pairs with asked first.
func sortByLikeness(names []string, asked string) {
	pairs := func(s string) map[string]bool {
		runes := []rune(strings.Join(nameTokens(s), " "))
		set := make(map[string]bool, len(runes))
		for i := 1; i < len(runes); i++ {
			set[string(runes[i-1:i+1])] = true
		}
		return set
	}
	want := pairs(asked)
	likeness := make(map[string]float64, len(names))
	for _, name := range names {
		have, shared := pairs(name), 0
		for pair := range have {
			if want[pair] {
				shared++
			}
		}
		likeness[name] = 2 * float64(shared) / float64(max(len(have)+len(want), 1))
	}
	slices.SortStableFunc(names, func(a, b string) int { return cmp.Compare(likeness[b], likeness[a]) })
}

// findTagIDsByNames scopes to userIDs; empty means unscoped, for superusers.
func findTagIDsByNames(app retrieverApp, names []string, userIDs []string) ([]string, error) {
	ids := make([]string, 0, len(names))
	seen := map[string]struct{}{}
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		records, err := findTagsByNameFilter(app, "name = {:name}", name, userIDs)
		if err != nil {
			return nil, err
		}
		if len(records) == 0 {
			// Substring match, so near-exact agent inputs still work.
			records, err = findTagsByNameFilter(app, "name ~ {:name}", name, userIDs)
			if err != nil {
				return nil, err
			}
		}
		for _, record := range records {
			if _, ok := seen[record.Id]; ok {
				continue
			}
			seen[record.Id] = struct{}{}
			ids = append(ids, record.Id)
		}
	}
	return ids, nil
}

func findTagsByNameFilter(app retrieverApp, filter, name string, userIDs []string) ([]*core.Record, error) {
	params := dbx.Params{"name": name}
	filter = scopeToUsers(filter, params, userIDs)
	records, err := app.FindRecordsByFilter("tags", filter, "name", 5, 0, params)
	if err != nil {
		return nil, fmt.Errorf("lookup tags: %w", err)
	}
	return records, nil
}

// scopeToUsers narrows filter to rows owned by one of userIDs, binding each
// into params; no ids leaves it unscoped.
func scopeToUsers(filter string, params dbx.Params, userIDs []string) string {
	if len(userIDs) == 0 {
		return filter
	}
	owners := make([]string, len(userIDs))
	for i, id := range userIDs {
		key := fmt.Sprintf("scopeUser%d", i)
		owners[i] = "user = {:" + key + "}"
		params[key] = id
	}
	return "(" + strings.Join(owners, " || ") + ") && (" + filter + ")"
}

func normalizeTagNames(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	out := make([]string, 0, len(names))
	seen := map[string]struct{}{}
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, name)
	}
	return out
}

func ocrSnippet(ocrText, query string) string {
	ocrText = strings.TrimSpace(ocrText)
	if ocrText == "" {
		return ""
	}
	lowerOCR := strings.ToLower(ocrText)
	lowerQuery := strings.ToLower(strings.TrimSpace(query))
	idx := -1
	if lowerQuery != "" {
		idx = strings.Index(lowerOCR, lowerQuery)
	}
	if idx < 0 {
		return strutil.TruncateRunes(ocrText, maxSnippetLen)
	}

	start := max(idx-snippetContext, 0)
	for start > 0 && !utf8.RuneStart(ocrText[start]) {
		start--
	}
	end := min(idx+len(query)+snippetContext, len(ocrText))
	for end < len(ocrText) && !utf8.RuneStart(ocrText[end]) {
		end++
	}

	snippet := strings.TrimSpace(ocrText[start:end])
	if start > 0 {
		snippet = "…" + snippet
	}
	if end < len(ocrText) {
		snippet += "…"
	}
	return strutil.TruncateRunes(snippet, maxSnippetLen)
}

func truncateDate(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 10 {
		return v[:10]
	}
	return v
}
