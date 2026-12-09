package appapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"

	"lemmary/backend/internal/ai"
	"lemmary/backend/internal/aiprovider"
	"lemmary/backend/internal/config"
	"lemmary/backend/internal/localai"
	"lemmary/backend/internal/testpb"
)

// One licensed fake model on a test server, so a download costs nothing.
func fakeLocalAI(t *testing.T) *localai.Manager {
	t.Helper()
	body := []byte("weights")
	sum := sha256.Sum256(body)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(body) }))
	t.Cleanup(srv.Close)
	prevAssets, prevModels := localai.Assets, localai.Models
	localai.Assets = []localai.Asset{{ID: "w", Dir: "w", Licence: localai.LicenceGemma, Files: []localai.File{
		{URL: "https://example.org/w.gguf", Size: int64(len(body)), SHA256: hex.EncodeToString(sum[:]), Path: "w.gguf"},
	}}}
	localai.Models = []localai.Model{{Job: localai.JobEmbed, ID: localai.ModelEmbeddingGemma, Assets: []string{"w"}}}
	t.Cleanup(func() { localai.Assets, localai.Models = prevAssets, prevModels })
	return localai.New(t.TempDir(), srv.URL, 1)
}

func localAIProvider(t *testing.T, app core.App) string {
	t.Helper()
	if err := config.EnsureDefaults(app, config.AIEnv{}); err != nil {
		t.Fatal(err)
	}
	collection, err := app.FindCollectionByNameOrId(aiprovider.CollectionName)
	if err != nil {
		t.Fatal(err)
	}
	record := core.NewRecord(collection)
	record.Set("sdk", aiprovider.SDKLemmaryLocalAI)
	record.Set("alias", "Local")
	if err := app.Save(record); err != nil {
		t.Fatal(err)
	}
	return record.Id
}

func postLocalAI(t *testing.T, app core.App, h func(*core.RequestEvent) error, body string) *httptest.ResponseRecorder {
	t.Helper()
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	admin := core.NewRecord(users)
	admin.SetEmail("admin@example.com")
	rec := httptest.NewRecorder()
	e := &core.RequestEvent{App: app, Auth: admin}
	e.Response = rec
	e.Request = httptest.NewRequest(http.MethodPost, "/api/app/local-ai/x", strings.NewReader(body))
	if err := h(e); err != nil {
		t.Fatal(err)
	}
	return rec
}

func TestLocalAIInstallWaitsForTheLicenceThenBinds(t *testing.T) {
	app := testpb.Open(t)
	m := fakeLocalAI(t)
	id := localAIProvider(t, app)
	install := `{"provider_id":"` + id + `","job":"embed","model":"embeddinggemma-300m"}`

	if rec := postLocalAI(t, app, handlePostLocalAIInstall(app, m), install); rec.Code != http.StatusConflict {
		t.Fatalf("install without consent = %d %s, want 409", rec.Code, rec.Body)
	}
	if st := m.Status()[0]; st.State != localai.StateAbsent {
		t.Fatalf("a refused install still downloaded: %+v", st)
	}

	if rec := postLocalAI(t, app, handlePostLocalAIAccept(app, m), `{"licence":"gemma"}`); rec.Code != http.StatusOK {
		t.Fatalf("accept = %d %s", rec.Code, rec.Body)
	}
	if rec := postLocalAI(t, app, handlePostLocalAIInstall(app, m), install); rec.Code != http.StatusAccepted {
		t.Fatalf("install = %d %s, want 202", rec.Code, rec.Body)
	}

	deadline := time.Now().Add(10 * time.Second)
	for {
		settings, err := app.FindRecordById(config.CollectionName, config.SingletonID)
		if err != nil {
			t.Fatal(err)
		}
		if settings.GetString("embedding_provider_id") == id {
			if got := settings.GetString("embedding_model"); got != localai.ModelEmbeddingGemma {
				t.Fatalf("bound model %q", got)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("never bound; status %+v", m.Status())
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !m.Ready(localai.JobEmbed, localai.ModelEmbeddingGemma) {
		t.Fatal("bound before the model was ready")
	}
}

func TestLocalAIInstallRefusesAnotherProvider(t *testing.T) {
	app := testpb.Open(t)
	m := fakeLocalAI(t)
	localAIProvider(t, app)
	rec := postLocalAI(t, app, handlePostLocalAIInstall(app, m), `{"provider_id":"nope","job":"embed","model":"embeddinggemma-300m"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

type queryRecorder struct{ sent []string }

func (q *queryRecorder) Name() string  { return "rec" }
func (q *queryRecorder) Model() string { return localai.ModelEmbeddingGemma }
func (q *queryRecorder) Dims() int     { return 0 }
func (q *queryRecorder) Embed(_ context.Context, inputs []string) (ai.EmbedResult, error) {
	q.sent = append(q.sent, inputs...)
	return ai.EmbedResult{Vectors: [][]float32{{1}}}, nil
}

// Every search query reaches the embedder through embedQueryFunc, which is
// where EmbeddingGemma's query prefix goes on.
func TestQueriesCarryTheModelsQueryPrefix(t *testing.T) {
	t.Parallel()
	rec := &queryRecorder{}
	if _, err := embedQueryFunc(rec)(context.Background(), "Stromrechnung 2024"); err != nil {
		t.Fatal(err)
	}
	if len(rec.sent) != 1 || rec.sent[0] != "task: search result | query: Stromrechnung 2024" {
		t.Fatalf("sent %q", rec.sent)
	}
}

// A finished download binds its job only if nobody chose since it was asked
// for: a binding saved meanwhile stays, and so does the recorded width.
func TestFinishedInstallLeavesALaterChoiceAlone(t *testing.T) {
	app := testpb.Open(t)
	id := localAIProvider(t, app)
	model, _ := localai.FindModel(localai.JobEmbed, localai.ModelEmbeddingGemma)
	settings, err := app.FindRecordById(config.CollectionName, config.SingletonID)
	if err != nil {
		t.Fatal(err)
	}
	asked := bindingOf(settings, localai.JobEmbed)

	settings.Set("embedding_provider_id", "other")
	settings.Set("embedding_model", "text-embedding-3-small")
	settings.Set("embedding_dims", 1536)
	if err := app.Save(settings); err != nil {
		t.Fatal(err)
	}
	if err := bindLocalAI(app, id, model, asked); err != nil {
		t.Fatal(err)
	}
	settings, _ = app.FindRecordById(config.CollectionName, config.SingletonID)
	if settings.GetString("embedding_provider_id") != "other" || settings.GetInt("embedding_dims") != 1536 {
		t.Fatalf("a later choice was overwritten: %s %s %d", settings.GetString("embedding_provider_id"),
			settings.GetString("embedding_model"), settings.GetInt("embedding_dims"))
	}

	if err := bindLocalAI(app, id, model, bindingOf(settings, localai.JobEmbed)); err != nil {
		t.Fatal(err)
	}
	settings, _ = app.FindRecordById(config.CollectionName, config.SingletonID)
	if settings.GetString("embedding_provider_id") != id || settings.GetInt("embedding_dims") != 0 {
		t.Fatal("an unchanged binding was not moved to the installed model")
	}
}
