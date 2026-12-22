package appapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/core"

	"lemmary/backend/internal/config"
	"lemmary/backend/internal/testpb"
)

type stubSweeper struct {
	started int
	running bool
	ticking bool
}

func (s *stubSweeper) StartSweep() bool {
	s.started++
	return !s.running
}

func (s *stubSweeper) SweepRunning() bool { return s.running }

func (s *stubSweeper) TickRunning() bool { return s.ticking }

// The admin has to be told where the binding is made: Maintenance has no model
// picker of its own.
func TestEmbeddingBackfillRefusesWithNoModelBound(t *testing.T) {
	t.Parallel()
	sweeper := &stubSweeper{}
	rec := httptest.NewRecorder()
	e := &core.RequestEvent{}
	e.Response = rec
	e.Request = httptest.NewRequest(http.MethodPost, "/api/app/embeddings/backfill", nil)

	// A nil app is the assertion that nothing is scanned: the refusal happens
	// before any database work.
	if err := handlePostEmbeddingBackfill(nil, &config.Runtime{}, sweeper)(e); err != nil {
		t.Fatalf("handler: %v", err)
	}

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusConflict)
	}
	if !strings.Contains(rec.Body.String(), "Settings") {
		t.Fatalf("the refusal must point at Settings, got %q", rec.Body.String())
	}
	if sweeper.started != 0 {
		t.Fatalf("started %d sweeps with no model bound", sweeper.started)
	}
}

// A cron tick is reported apart from a sweep: the page says it is working, and
// still lets the admin start a sweep.
func TestEmbeddingBackfillReportsTheScheduledRun(t *testing.T) {
	app := testpb.Open(t)
	rec := httptest.NewRecorder()
	e := &core.RequestEvent{App: app}
	e.Response = rec
	e.Request = httptest.NewRequest(http.MethodGet, "/api/app/embeddings/backfill", nil)

	if err := handleGetEmbeddingBackfill(app, &config.Runtime{}, &stubSweeper{ticking: true})(e); err != nil {
		t.Fatalf("handler: %v", err)
	}
	if body := rec.Body.String(); !strings.Contains(body, `"running":false,"scheduled":true`) {
		t.Fatalf("body = %s, want a scheduled run that is not a sweep", body)
	}
}
