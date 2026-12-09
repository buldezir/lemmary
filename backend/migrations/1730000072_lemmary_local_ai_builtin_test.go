package migrations

import (
	"testing"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"

	"lemmary/backend/internal/aiprovider"
	"lemmary/backend/internal/config"
)

// A row and bindings shaped like an instance running the Linux sidecar today:
// its text model on extraction and research, bge-m3 embeddings, LightOnOCR.
func TestLemmaryLocalAISidecarRowBecomesBuiltIn(t *testing.T) {
	app := bootMigratedApp(t)
	if err := config.EnsureDefaults(app, config.AIEnv{}); err != nil {
		t.Fatal(err)
	}
	providers, err := app.FindCollectionByNameOrId(aiprovider.CollectionName)
	if err != nil {
		t.Fatal(err)
	}
	save := func(sdk, alias, baseURL string) string {
		r := core.NewRecord(providers)
		r.Set("sdk", sdk)
		r.Set("alias", alias)
		r.Set("base_url", baseURL)
		r.Set("api_key", "unused")
		if err := app.Save(r); err != nil {
			t.Fatal(err)
		}
		return r.Id
	}
	local := save(aiprovider.SDKLemmaryLocalAI, "Lemmary Local AI", "http://gpu.lan:5001/v1")
	other := save(aiprovider.SDKOpenAI, "OpenAI", "")

	settings, err := app.FindRecordById(config.CollectionName, config.SingletonID)
	if err != nil {
		t.Fatal(err)
	}
	for field, value := range map[string]any{
		"extract_provider_id": local, "extract_model": "qwen3.6-35b-a3b",
		"research_provider_id": other, "research_model": "gpt-6-sol",
		"ocr_provider_id": local, "ocr_model": "lightonocr-2",
		"embedding_provider_id": local, "embedding_model": "BAAI/bge-m3", "embedding_dims": 1024,
	} {
		settings.Set(field, value)
	}
	if err := app.Save(settings); err != nil {
		t.Fatal(err)
	}

	for range 2 { // idempotent: a managed instance re-runs nothing, but a retry must be harmless
		if err := convertLemmaryLocalAI(app); err != nil {
			t.Fatal(err)
		}
	}

	row, err := app.FindRecordById(aiprovider.CollectionName, local)
	if err != nil {
		t.Fatal(err)
	}
	if row.GetString("base_url") != "" || row.GetString("api_key") != "" {
		t.Fatalf("address or key kept: %q %q", row.GetString("base_url"), row.GetString("api_key"))
	}
	if got := row.GetString("alias"); got != "Lemmary Engine" {
		t.Fatalf("alias = %q, want the sidecar's default renamed", got)
	}
	settings, _ = app.FindRecordById(config.CollectionName, config.SingletonID)
	for field, want := range map[string]any{
		"extract_provider_id": "", "extract_model": "",
		"research_provider_id": other, "research_model": "gpt-6-sol",
		"ocr_provider_id": "", "ocr_model": "",
		"embedding_provider_id": "", "embedding_model": "", "embedding_dims": 0.0,
	} {
		if got := settings.Get(field); got != want {
			t.Errorf("%s = %v, want %v", field, got, want)
		}
	}
}

// A binding already on a model the built-in provider has is left alone.
func TestLemmaryLocalAIBuiltInBindingsSurvive(t *testing.T) {
	app := bootMigratedApp(t)
	if err := config.EnsureDefaults(app, config.AIEnv{}); err != nil {
		t.Fatal(err)
	}
	providers, _ := app.FindCollectionByNameOrId(aiprovider.CollectionName)
	r := core.NewRecord(providers)
	r.Set("sdk", aiprovider.SDKLemmaryLocalAI)
	r.Set("alias", "Local")
	if err := app.Save(r); err != nil {
		t.Fatal(err)
	}
	settings, _ := app.FindRecordById(config.CollectionName, config.SingletonID)
	settings.Set("ocr_provider_id", r.Id)
	settings.Set("ocr_model", "tesseract")
	settings.Set("embedding_provider_id", r.Id)
	settings.Set("embedding_model", "embeddinggemma-300m")
	settings.Set("embedding_dims", 768)
	if err := app.Save(settings); err != nil {
		t.Fatal(err)
	}
	if err := convertLemmaryLocalAI(app); err != nil {
		t.Fatal(err)
	}
	settings, _ = app.FindRecordById(config.CollectionName, config.SingletonID)
	if settings.GetString("ocr_model") != "tesseract" || settings.GetString("embedding_model") != "embeddinggemma-300m" || settings.GetInt("embedding_dims") != 768 {
		t.Fatalf("built-in bindings changed: %v", settings)
	}
}

// One row per sidecar becomes the one built-in row, the oldest, which takes
// over the others' bindings before they are judged.
func TestLemmaryLocalAIRowsMergeIntoOne(t *testing.T) {
	app := bootMigratedApp(t)
	if err := config.EnsureDefaults(app, config.AIEnv{}); err != nil {
		t.Fatal(err)
	}
	providers, _ := app.FindCollectionByNameOrId(aiprovider.CollectionName)
	var ids []string
	for _, alias := range []string{"Mac OCR", "Linux embeddings"} {
		r := core.NewRecord(providers)
		r.Set("sdk", aiprovider.SDKLemmaryLocalAI)
		r.Set("alias", alias)
		if err := app.Save(r); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, r.Id)
		time.Sleep(2 * time.Millisecond)
	}
	settings, _ := app.FindRecordById(config.CollectionName, config.SingletonID)
	settings.Set("embedding_provider_id", ids[1])
	settings.Set("embedding_model", "embeddinggemma-300m")
	if err := app.Save(settings); err != nil {
		t.Fatal(err)
	}
	if err := convertLemmaryLocalAI(app); err != nil {
		t.Fatal(err)
	}
	rows, _ := app.FindAllRecords(aiprovider.CollectionName, dbx.HashExp{"sdk": aiprovider.SDKLemmaryLocalAI})
	if len(rows) != 1 || rows[0].Id != ids[0] {
		t.Fatalf("rows = %v, want only the oldest %s", rows, ids[0])
	}
	settings, _ = app.FindRecordById(config.CollectionName, config.SingletonID)
	if settings.GetString("embedding_provider_id") != ids[0] || settings.GetString("embedding_model") != "embeddinggemma-300m" {
		t.Fatalf("embedding binding = %q %q, want it moved to the kept row", settings.GetString("embedding_provider_id"), settings.GetString("embedding_model"))
	}
}
