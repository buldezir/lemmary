package worker

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"

	"lemmary/backend/internal/ai"
	"lemmary/backend/internal/aiprovider"
	"lemmary/backend/internal/config"
	"lemmary/backend/internal/embedstore"
	"lemmary/backend/internal/testpb"
)

// A controllable now, so the deadline rules need no test that waits half an hour.
type fixedClock struct {
	now  time.Time
	step time.Duration
}

func (c *fixedClock) Now() time.Time {
	out := c.now
	c.now = c.now.Add(c.step)
	return out
}

func TestSweepLoopKeepsGoingUntilTheBacklogIsEmpty(t *testing.T) {
	t.Parallel()
	batches := []batchResult{
		{Candidates: 20, Embedded: 20},
		{Candidates: 20, Embedded: 18, Failed: 2},
		{Candidates: 7, Embedded: 7},
		{},
	}
	calls := 0

	summary, err := sweepLoop(time.Now, time.Now().Add(time.Hour), func() (batchResult, error) {
		res := batches[calls]
		calls++
		return res, nil
	})
	if err != nil {
		t.Fatalf("sweepLoop: %v", err)
	}
	if calls != len(batches) {
		t.Fatalf("ran %d batches, want %d: the sweep must ask again until a batch finds nothing", calls, len(batches))
	}
	if summary.Embedded != 45 || summary.Failed != 2 || summary.Batches != 4 {
		t.Fatalf("summary = %+v", summary)
	}
}

// The candidate query and the freshness check can disagree; without this rule
// the sweep asks for the same batch until its deadline.
func TestSweepLoopStopsWhenABatchMovesNothing(t *testing.T) {
	t.Parallel()
	calls := 0

	summary, err := sweepLoop(time.Now, time.Now().Add(time.Hour), func() (batchResult, error) {
		calls++
		return batchResult{Candidates: 5, Skipped: 5}, nil
	})
	if err != nil {
		t.Fatalf("sweepLoop: %v", err)
	}
	if calls != 1 {
		t.Fatalf("ran %d batches, want 1: a batch that embedded nothing would repeat forever", calls)
	}
	if summary.Skipped != 5 {
		t.Fatalf("summary = %+v", summary)
	}
}

// What was left when the model changed is a new backlog, not a stuck one.
func TestSweepLoopGoesOnAfterARebind(t *testing.T) {
	t.Parallel()
	batches := []batchResult{{Candidates: 5, Rebound: true}, {Candidates: 5, Embedded: 5}, {}}
	calls := 0

	summary, err := sweepLoop(time.Now, time.Now().Add(time.Hour), func() (batchResult, error) {
		res := batches[calls]
		calls++
		return res, nil
	})
	if err != nil {
		t.Fatalf("sweepLoop: %v", err)
	}
	if summary.Embedded != 5 {
		t.Fatalf("summary = %+v, want the sweep to carry on with the new model", summary)
	}
}

func TestSweepLoopStopsAtItsDeadline(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 9, 2, 12, 0, 0, 0, time.UTC)
	clock := &fixedClock{now: start, step: time.Minute}
	calls := 0

	summary, err := sweepLoop(clock.Now, start.Add(3*time.Minute), func() (batchResult, error) {
		calls++
		// Always more work to do: only the clock can end this sweep.
		return batchResult{Candidates: 20, Embedded: 20}, nil
	})
	if err != nil {
		t.Fatalf("sweepLoop: %v", err)
	}
	if calls != 3 {
		t.Fatalf("ran %d batches, want 3 before the deadline", calls)
	}
	if summary.Batches != 3 {
		t.Fatalf("summary = %+v", summary)
	}
}

// The budget is a ceiling, not a minimum.
func TestSweepLoopRunsNothingPastTheDeadline(t *testing.T) {
	t.Parallel()
	now := time.Now()
	calls := 0

	if _, err := sweepLoop(func() time.Time { return now }, now, func() (batchResult, error) {
		calls++
		return batchResult{}, nil
	}); err != nil {
		t.Fatalf("sweepLoop: %v", err)
	}
	if calls != 0 {
		t.Fatalf("ran %d batches, want 0", calls)
	}
}

func TestSweepLoopReportsABatchFailure(t *testing.T) {
	t.Parallel()
	boom := errors.New("candidates query failed")
	calls := 0

	summary, err := sweepLoop(time.Now, time.Now().Add(time.Hour), func() (batchResult, error) {
		calls++
		if calls == 2 {
			return batchResult{}, boom
		}
		return batchResult{Candidates: 20, Embedded: 20}, nil
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
	if calls != 2 {
		t.Fatalf("ran %d batches, want 2: a failing batch ends the sweep", calls)
	}
	// Work done before the failure is still reported.
	if summary.Embedded != 20 {
		t.Fatalf("summary = %+v", summary)
	}
}

func TestStartSweepRefusesToOverlapItself(t *testing.T) {
	t.Parallel()
	// A nil app is the assertion: a second sweep past the guard would panic.
	b := &Backfiller{rt: &config.Runtime{}}
	b.sweeping.Store(true)

	if b.StartSweep() {
		t.Fatal("StartSweep started a second sweep while one was running")
	}
	if !b.SweepRunning() {
		t.Fatal("SweepRunning() = false while a sweep is in flight")
	}
}

// A tick during a sweep has to give up rather than embed the same batch.
func TestCronTickSkipsWhileASweepHoldsTheLock(t *testing.T) {
	t.Parallel()
	b := &Backfiller{}
	b.running.Lock()
	defer b.running.Unlock()

	b.tick()
}

// With no model bound the sweep must work that out before it touches the app,
// which is the state a fresh install is in.
func TestSweepWithoutAnEmbedderTouchesNothing(t *testing.T) {
	t.Parallel()
	b := &Backfiller{rt: &config.Runtime{}}

	if summary := b.sweep(); summary.Batches != 0 {
		t.Fatalf("summary = %+v, want an empty sweep", summary)
	}
}

func TestStartSweepClearsItsFlagWhenTheSweepEnds(t *testing.T) {
	t.Parallel()
	b := &Backfiller{rt: &config.Runtime{}}

	if !b.StartSweep() {
		t.Fatal("StartSweep() = false with no sweep running")
	}
	deadline := time.Now().Add(2 * time.Second)
	for b.SweepRunning() {
		if time.Now().After(deadline) {
			t.Fatal("the sweep flag was never cleared; the button would stay disabled forever")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !b.StartSweep() {
		t.Fatal("a finished sweep must not block the next one")
	}
}

// EMBEDDING_BACKFILL_BATCH=0 turns the schedule off; the Maintenance sweep is an
// explicit click, so it still needs a batch size.
func TestSweepBatchSurvivesADisabledCron(t *testing.T) {
	t.Parallel()
	cases := map[int]int{0: defaultBackfillBatch, -5: defaultBackfillBatch, 7: 7}
	for batch, want := range cases {
		b := &Backfiller{batch: batch}
		if got := b.sweepBatch(); got != want {
			t.Fatalf("sweepBatch() with batch=%d = %d, want %d", batch, got, want)
		}
	}
}

// backfillFixture is an archive of two documents and an embedding server that
// runs onRequest before it answers.
func backfillFixture(t *testing.T, onRequest func()) (*Backfiller, core.App, []string) {
	t.Helper()
	app := testpb.Open(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Input []string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		onRequest()
		data := make([]map[string]any, len(body.Input))
		for i := range data {
			data[i] = map[string]any{"object": "embedding", "index": i, "embedding": []float32{1, 0, 0}}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": data})
	}))
	t.Cleanup(srv.Close)

	if err := config.EnsureDefaults(app, config.AIEnv{}); err != nil {
		t.Fatal(err)
	}
	collection, err := app.FindCollectionByNameOrId(aiprovider.CollectionName)
	if err != nil {
		t.Fatal(err)
	}
	provider := core.NewRecord(collection)
	provider.Set("sdk", aiprovider.SDKLocalEmbeddings)
	provider.Set("alias", "Embeddings")
	provider.Set("base_url", srv.URL)
	if err := app.Save(provider); err != nil {
		t.Fatal(err)
	}
	bindEmbeddingModel(t, app, provider.Id, "model-a")

	owner := makeUserForDrain(t, app, "owner@example.com")
	ids := make([]string, 2)
	for i, title := range []string{"first", "second"} {
		ids[i] = makeImageDocument(t, app, owner, title)
		if _, err := app.DB().NewQuery(`UPDATE documents SET ocr_text = 'Die Rechnung wurde bezahlt.',
			processing_status = 'completed', created = {:created} WHERE id = {:id}`).
			Bind(map[string]any{"id": ids[i], "created": title}).Execute(); err != nil {
			t.Fatal(err)
		}
	}

	rt := config.NewRuntime(config.AIEnv{})
	if err := rt.Reload(app); err != nil {
		t.Fatal(err)
	}
	if rt.Snapshot().Embedder == nil {
		t.Fatal("no embedder bound")
	}
	return NewBackfiller(app, rt, nil), app, ids
}

func bindEmbeddingModel(t *testing.T, app core.App, providerID, model string) {
	t.Helper()
	settings, err := app.FindRecordById(config.CollectionName, config.SingletonID)
	if err != nil {
		t.Fatal(err)
	}
	if providerID != "" {
		settings.Set("embedding_provider_id", providerID)
	}
	settings.Set("embedding_model", model)
	settings.Set("embedding_dims", 0)
	if err := app.Save(settings); err != nil {
		t.Fatal(err)
	}
}

func embeddingState(t *testing.T, app core.App, id string) (embedstore.State, bool) {
	t.Helper()
	state, found, err := embedstore.Get(app.DB(), id)
	if err != nil {
		t.Fatal(err)
	}
	return state, found
}

// A document slower than the whole budget has to be stored when it is done:
// cut off, it would be embedded from the start again on every retry.
func TestBatchFinishesTheDocumentThatOutlastsItsBudget(t *testing.T) {
	const budget = 300 * time.Millisecond
	b, app, ids := backfillFixture(t, func() { time.Sleep(2 * budget) })

	res, err := b.embedBatch(b.rt.Snapshot(), 20, time.Now().Add(budget), app.Logger())
	if err != nil {
		t.Fatal(err)
	}
	if res.Candidates != 2 || res.Embedded != 1 || res.Failed != 0 {
		t.Fatalf("batch = %+v, want the first document embedded and the second not started", res)
	}
	if state, _ := embeddingState(t, app, ids[0]); state.Status != embedstore.StatusOK || state.ChunkCount == 0 {
		t.Fatalf("first document = %+v, want it stored", state)
	}
	if _, found := embeddingState(t, app, ids[1]); found {
		t.Fatal("the second document was started after the budget ran out")
	}
}

// Finishing the document would go on asking the old model, and recording its
// vector length would make every answer of the new one a mismatch.
func TestBatchStopsWhenTheModelIsChanged(t *testing.T) {
	var b *Backfiller
	var app core.App
	var ids []string
	b, app, ids = backfillFixture(t, func() {
		bindEmbeddingModel(t, app, "", "model-b")
		if err := b.rt.Reload(app); err != nil {
			t.Error(err)
		}
	})

	res, err := b.embedBatch(b.rt.Snapshot(), 20, time.Now().Add(time.Minute), app.Logger())
	if err != nil {
		t.Fatal(err)
	}
	if !res.Rebound || res.Embedded != 0 || res.Failed != 0 {
		t.Fatalf("batch = %+v, want it cut short with nothing failed", res)
	}
	for _, id := range ids {
		if state, found := embeddingState(t, app, id); found {
			t.Fatalf("document left with %+v; the new model would wait out a backoff", state)
		}
	}
	settings, err := app.FindRecordById(config.CollectionName, config.SingletonID)
	if err != nil {
		t.Fatal(err)
	}
	if dims := settings.GetInt("embedding_dims"); dims != 0 {
		t.Fatalf("embedding_dims = %d, recorded from the model that is no longer bound", dims)
	}
	if ids, err := embedstore.Candidates(app.DB(), ai.StoredModel("model-b"), 0, 1, 20, time.Now()); err != nil || len(ids) != 2 {
		t.Fatalf("candidates for the new model = %v, %v; want both documents", ids, err)
	}
}

// The first answer saves the vector length, which reloads the runtime with the
// same model bound; that must not read as a change of model.
func TestBatchGoesOnAfterRecordingTheDimensions(t *testing.T) {
	b, app, _ := backfillFixture(t, func() {})
	app.OnRecordAfterUpdateSuccess(config.CollectionName).BindFunc(func(e *core.RecordEvent) error {
		if err := b.rt.Reload(e.App); err != nil {
			t.Error(err)
		}
		return e.Next()
	})

	res, err := b.embedBatch(b.rt.Snapshot(), 20, time.Now().Add(time.Minute), app.Logger())
	if err != nil {
		t.Fatal(err)
	}
	if res.Embedded != 2 || res.Rebound {
		t.Fatalf("batch = %+v, want both documents embedded", res)
	}
}

func TestShutdownCutsABatchShort(t *testing.T) {
	var b *Backfiller
	var app core.App
	var ids []string
	b, app, ids = backfillFixture(t, func() {
		if err := app.OnTerminate().Trigger(&core.TerminateEvent{App: app}); err != nil {
			t.Error(err)
		}
	})

	res, err := b.embedBatch(b.rt.Snapshot(), 20, time.Now().Add(time.Minute), app.Logger())
	if err != nil {
		t.Fatal(err)
	}
	if res.Embedded != 0 || res.Failed != 0 || res.Rebound {
		t.Fatalf("batch = %+v, want it to end with nothing embedded or failed", res)
	}
	if state, found := embeddingState(t, app, ids[0]); found {
		t.Fatalf("a shutdown left %+v on the document", state)
	}
}

func TestDocumentEditedWhileItIsEmbeddedStaysInTheBacklog(t *testing.T) {
	var b *Backfiller
	var app core.App
	var ids []string
	b, app, ids = backfillFixture(t, func() {
		if _, err := app.DB().NewQuery(`UPDATE documents SET ocr_text = 'Korrigierter Text.' WHERE id = {:id}`).
			Bind(map[string]any{"id": ids[0]}).Execute(); err != nil {
			t.Error(err)
		}
	})

	if _, err := b.embedBatch(b.rt.Snapshot(), 20, time.Now().Add(time.Minute), app.Logger()); err != nil {
		t.Fatal(err)
	}
	if state, _ := embeddingState(t, app, ids[0]); !state.Stale {
		t.Fatalf("edited document = %+v, want it stale: its vectors are of the old text", state)
	}
	if state, _ := embeddingState(t, app, ids[1]); state.Stale {
		t.Fatalf("untouched document = %+v, want it fresh", state)
	}
}

type afterStore func()

func (f afterStore) ChunksReplaced(core.App, string) { f() }
func (f afterStore) ChunksDeleted(string)            {}

// Once the vectors are stored the document reads as done, so what follows from
// that has to happen even if the batch was cut short in the meantime.
func TestBatchCutShortAfterStoringADocumentStillFollowsUp(t *testing.T) {
	cases := map[string]struct {
		cut  func(*testing.T, *Backfiller, core.App)
		dims int
	}{
		"shutdown": {dims: 3, cut: func(t *testing.T, _ *Backfiller, app core.App) {
			if err := app.OnTerminate().Trigger(&core.TerminateEvent{App: app}); err != nil {
				t.Error(err)
			}
		}},
		"model changed": {dims: 0, cut: func(t *testing.T, b *Backfiller, app core.App) {
			bindEmbeddingModel(t, app, "", "model-b")
			if err := b.rt.Reload(app); err != nil {
				t.Error(err)
			}
		}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var b *Backfiller
			var app core.App
			var ids []string
			b, app, ids = backfillFixture(t, func() {
				if _, err := app.DB().NewQuery(`UPDATE documents SET ocr_text = 'Korrigierter Text.' WHERE id = {:id}`).
					Bind(map[string]any{"id": ids[0]}).Execute(); err != nil {
					t.Error(err)
				}
			})
			embedstore.SetListener(afterStore(func() { tc.cut(t, b, app) }))
			t.Cleanup(func() { embedstore.SetListener(nil) })

			res, err := b.embedBatch(b.rt.Snapshot(), 20, time.Now().Add(time.Minute), app.Logger())
			if err != nil {
				t.Fatal(err)
			}
			if res.Embedded != 1 || res.Failed != 0 {
				t.Fatalf("batch = %+v, want the stored document counted and the second not started", res)
			}
			if state, _ := embeddingState(t, app, ids[0]); !state.Stale {
				t.Fatalf("edited document = %+v, want it stale", state)
			}
			settings, err := app.FindRecordById(config.CollectionName, config.SingletonID)
			if err != nil {
				t.Fatal(err)
			}
			if got := settings.GetInt("embedding_dims"); got != tc.dims {
				t.Fatalf("embedding_dims = %d, want %d", got, tc.dims)
			}
		})
	}
}
