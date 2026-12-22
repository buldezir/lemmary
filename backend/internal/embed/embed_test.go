package embed

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"

	"lemmary/backend/internal/ai"
	"lemmary/backend/internal/chunk"
	"lemmary/backend/internal/embedstore"
	"lemmary/backend/internal/models"
	"lemmary/backend/internal/testpb"
)

func freshState() embedstore.State {
	return embedstore.State{
		DocumentID:     "doc1",
		Model:          "text-embedding-3-small",
		Dims:           1536,
		ChunkerVersion: chunk.Version,
		TextHash:       embedstore.TextHash("body"),
		Status:         embedstore.StatusOK,
	}
}

func TestIsFreshAcceptsAnUnchangedDocument(t *testing.T) {
	t.Parallel()
	state := freshState()

	if !IsFresh(state, state.Model, state.Dims, state.TextHash) {
		t.Fatal("an unchanged document should be fresh")
	}
}

func TestIsFreshRejectsEveryReasonToReEmbed(t *testing.T) {
	t.Parallel()
	base := freshState()

	cases := map[string]func(*embedstore.State){
		"a failed run":         func(s *embedstore.State) { s.Status = embedstore.StatusFailed },
		"an edit marked stale": func(s *embedstore.State) { s.Stale = true },
		"a different model":    func(s *embedstore.State) { s.Model = "other-model" },
		"an older chunker":     func(s *embedstore.State) { s.ChunkerVersion = chunk.Version - 1 },
		"different dimensions": func(s *embedstore.State) { s.Dims = 3072 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			state := base
			mutate(&state)
			if IsFresh(state, base.Model, base.Dims, base.TextHash) {
				t.Fatalf("%s should not read as fresh", name)
			}
		})
	}

	if IsFresh(base, base.Model, base.Dims, embedstore.TextHash("edited body")) {
		t.Fatal("changed OCR text should not read as fresh")
	}
}

// Treating an unknown dimension count as wrong would re-embed the whole archive
// on every tick.
func TestIsFreshIgnoresUnknownDimensions(t *testing.T) {
	t.Parallel()
	state := freshState()

	if !IsFresh(state, state.Model, 0, state.TextHash) {
		t.Fatal("dims 0 means unverified, not wrong")
	}
}

func planTestDocument(t *testing.T, ocrText string) *core.Record {
	t.Helper()
	collection := core.NewBaseCollection("documents")
	collection.Fields.Add(&core.TextField{Name: "ocr_text", Max: models.MaxOCRTextRunes})
	record := core.NewRecord(collection)
	record.Id = "doc1"
	record.Set("ocr_text", ocrText)
	return record
}

func TestPlanPairsInputsWithChunks(t *testing.T) {
	t.Parallel()
	ocrText := strings.Repeat("Die Rechnung wurde bezahlt. ", 300)
	doc := planTestDocument(t, ocrText)
	pieces, _ := chunk.Split(ocrText, chunk.DefaultOptions())

	inputs, chunks := plan(doc, ocrText, pieces)

	if len(inputs) != len(chunks) {
		t.Fatalf("%d inputs for %d chunks", len(inputs), len(chunks))
	}
	if len(chunks) != len(pieces) {
		t.Fatalf("got %d chunks for %d pieces", len(chunks), len(pieces))
	}
	for i, c := range chunks {
		// Ordinals are what the index and the passage layer address a passage by.
		if c.Ordinal != i {
			t.Fatalf("chunk %d has ordinal %d", i, c.Ordinal)
		}
		if c.DocumentID != "doc1" {
			t.Fatalf("chunk %d has document %q", i, c.DocumentID)
		}
		// A chunk is offsets, not a copy, so they must address the very text
		// that was sent to the provider.
		if inputs[i] != chunk.Compact(ocrText[c.StartByte:c.EndByte]) {
			t.Fatalf("input %d does not match its stored range", i)
		}
	}
}

func TestPlanSendsTablesWithoutPadding(t *testing.T) {
	t.Parallel()
	ocrText := "| Betrag" + strings.Repeat(" ", 80) + "|\n|" + strings.Repeat("-", 90) + "|\n| 12,99 €" + strings.Repeat(" ", 79) + "|"
	doc := planTestDocument(t, ocrText)
	pieces, _ := chunk.Split(ocrText, chunk.DefaultOptions())

	inputs, _ := plan(doc, ocrText, pieces)

	if want := "| Betrag |\n|---|\n| 12,99 € |"; len(inputs) != 1 || inputs[0] != want {
		t.Fatalf("inputs = %q, want [%q]", inputs, want)
	}
}

// Nothing but the OCR text is embedded: no metadata passage, and no hole at
// ordinal 0 where one used to sit.
func TestPlanEmbedsOnlyTheOCRText(t *testing.T) {
	t.Parallel()
	ocrText := "A short note about the boiler service."
	doc := planTestDocument(t, ocrText)
	doc.Set("title", "Boiler service invoice")
	pieces, _ := chunk.Split(ocrText, chunk.DefaultOptions())

	inputs, chunks := plan(doc, ocrText, pieces)

	if len(chunks) != 1 || len(inputs) != 1 {
		t.Fatalf("got %d chunks / %d inputs, want 1 each", len(chunks), len(inputs))
	}
	if chunks[0].Ordinal != 0 {
		t.Fatalf("chunk = %+v, want ordinal 0", chunks[0])
	}
	if inputs[0] != ocrText {
		t.Fatalf("input 0 = %q, want the OCR text alone", inputs[0])
	}
}

// A binding, not a client: the tests only ask what model and length a row
// should record.
type stubEmbedder struct {
	model string
	dims  int
}

func (s stubEmbedder) Name() string  { return "stub" }
func (s stubEmbedder) Model() string { return s.model }
func (s stubEmbedder) Dims() int     { return s.dims }
func (s stubEmbedder) Embed(context.Context, []string) (ai.EmbedResult, error) {
	return ai.EmbedResult{}, errors.New("stubEmbedder does not embed")
}

// A document that yields no passages used to return Skipped without writing
// anything, so the backfill selected it again on every tick. The row it writes
// now has to read as fresh, or the loop comes back.
func TestEmptyStateStopsTheDocumentComingBack(t *testing.T) {
	t.Parallel()
	embedder := stubEmbedder{model: "text-embedding-3-small", dims: 1536}
	doc := planTestDocument(t, "\n\n  \t\n")
	textHash := embedstore.TextHash(doc.GetString("ocr_text"))

	state := emptyState(doc, embedder, textHash)

	if state.DocumentID != doc.Id || state.Status != embedstore.StatusOK || state.ChunkCount != 0 {
		t.Fatalf("terminal row = %+v", state)
	}
	if !IsFresh(state, embedder.Model(), embedder.Dims(), textHash) {
		t.Fatalf("the terminal row does not read as fresh: %+v", state)
	}
	// Terminal for this text only: re-OCR and it is a candidate again.
	if IsFresh(state, embedder.Model(), embedder.Dims(), embedstore.TextHash("real text now")) {
		t.Fatal("re-OCRed text should not be covered by the previous terminal row")
	}
	if IsFresh(state, "another-model", embedder.Dims(), textHash) {
		t.Fatal("a model switch should not be covered by the previous terminal row")
	}
}

func TestRetryDelayGrowsAndStops(t *testing.T) {
	t.Parallel()

	if got := retryDelay(0); got != retryBase {
		t.Fatalf("retryDelay(0) = %v, want %v", got, retryBase)
	}
	if got := retryDelay(1); got != 2*retryBase {
		t.Fatalf("retryDelay(1) = %v, want %v", got, 2*retryBase)
	}
	if got := retryDelay(3); got != 8*retryBase {
		t.Fatalf("retryDelay(3) = %v, want %v", got, 8*retryBase)
	}
	if got := retryDelay(50); got != retryMax {
		t.Fatalf("retryDelay(50) = %v, want the %v cap", got, retryMax)
	}
	if got := retryDelay(-1); got != retryBase {
		t.Fatalf("retryDelay(-1) = %v, want %v", got, retryBase)
	}
	// Reachable in a working day, or a document that failed once during an
	// outage would never come back.
	if retryMax > 24*time.Hour {
		t.Fatalf("retryMax = %v", retryMax)
	}
}

// recordingEmbedder answers with one short vector per input and keeps what it
// was sent.
type recordingEmbedder struct {
	stubEmbedder
	sent [][]string
}

func (r *recordingEmbedder) Embed(_ context.Context, inputs []string) (ai.EmbedResult, error) {
	r.sent = append(r.sent, inputs)
	out := ai.EmbedResult{Vectors: make([][]float32, len(inputs))}
	for i := range inputs {
		out.Vectors[i] = []float32{1, 0, 0, 0}
	}
	return out, nil
}

// The document path sends EmbeddingGemma its document prefix and records the
// prefix's digest with the vectors, so a later prefix change reads as stale and
// the backfill picks the document up again.
func TestEmbedDocumentSendsThePrefixAndStoresItsFingerprint(t *testing.T) {
	app := testpb.Open(t)
	if err := embedstore.EnsureSchema(app.DB()); err != nil {
		t.Fatal(err)
	}
	doc := planTestDocument(t, "Die Rechnung wurde bezahlt.")
	embedder := &recordingEmbedder{model: "embeddinggemma-300m"}

	if _, err := EmbedDocument(context.Background(), app, embedder, doc, false, nil); err != nil {
		t.Fatal(err)
	}
	if len(embedder.sent) != 1 || !strings.HasPrefix(embedder.sent[0][0], "title: none | text: ") {
		t.Fatalf("sent %q, want the document prefix", embedder.sent)
	}
	state, _, err := embedstore.Get(app.DB(), doc.Id)
	if err != nil {
		t.Fatal(err)
	}
	if state.Model != ai.StoredModel("embeddinggemma-300m") {
		t.Fatalf("stored model %q", state.Model)
	}

	// Vectors written before the prefix (or with another one) carry another
	// fingerprint, and are re-embedded rather than skipped.
	if _, err := app.DB().NewQuery(`UPDATE document_embeddings SET model = 'embeddinggemma-300m'`).Execute(); err != nil {
		t.Fatal(err)
	}
	if res, err := EmbedDocument(context.Background(), app, embedder, doc, false, nil); err != nil || res.Skipped {
		t.Fatalf("an old fingerprint was taken as fresh: %+v, %v", res, err)
	}
}

type failingEmbedder struct {
	stubEmbedder
	err error
}

func (f failingEmbedder) Embed(context.Context, []string) (ai.EmbedResult, error) {
	return ai.EmbedResult{}, f.err
}

// A provider failure earns a backoff; the caller stopping does not, or a
// shutdown would hold the document back for it.
func TestEmbedDocumentMarksAFailureButNotACancellation(t *testing.T) {
	app := testpb.Open(t)
	if err := embedstore.EnsureSchema(app.DB()); err != nil {
		t.Fatal(err)
	}
	doc := planTestDocument(t, "Die Rechnung wurde bezahlt.")
	doc.Id = "embeddocument01"

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := EmbedDocument(ctx, app, failingEmbedder{err: ctx.Err()}, doc, false, nil); err == nil {
		t.Fatal("a cancelled embed reported success")
	}
	if state, found, err := embedstore.Get(app.DB(), doc.Id); err != nil || found {
		t.Fatalf("state after a cancellation = %+v, %v, %v; want none", state, found, err)
	}

	if _, err := EmbedDocument(context.Background(), app, failingEmbedder{err: context.DeadlineExceeded}, doc, false, nil); err == nil {
		t.Fatal("a failed embed reported success")
	}
	state, _, err := embedstore.Get(app.DB(), doc.Id)
	if err != nil {
		t.Fatal(err)
	}
	if state.Status != embedstore.StatusFailed || state.NextAttemptAt == "" {
		t.Fatalf("state after a timed-out request = %+v, want failed with a backoff", state)
	}
}
