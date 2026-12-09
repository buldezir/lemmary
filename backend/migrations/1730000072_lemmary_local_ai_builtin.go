package migrations

import (
	"database/sql"
	"errors"
	"slices"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"

	"lemmary/backend/internal/aiprovider"
)

// The lemmary_local_ai SDK changed from Lemmary Local AI, a sidecar app at an
// address, to Lemmary Engine, built into the app (internal/localai). A row from
// before points at a sidecar that is being retired, with models the built-in
// provider does not have, so:
//
//   - its address and key go, and the sidecar's default alias becomes the new
//     name;
//   - language-model bindings to it go: it no longer chats;
//   - an embedding binding to another model (BAAI/bge-m3) goes, so search falls
//     back to keywords with no data lost, and the archive re-embeds once the
//     new model is bound;
//   - an OCR binding to another model (lightonocr-2, apple-vision-ocr) goes.
//
// Left bound to nothing, the row shows as needing setup in Admin. Several such
// rows (one per sidecar) become one, the oldest, with the others' bindings: the
// built-in provider allows a single row.
func init() {
	m.Register(convertLemmaryLocalAI, nil)
}

func convertLemmaryLocalAI(app core.App) error {
	rows, err := app.FindRecordsByFilter(aiprovider.CollectionName, "sdk = {:sdk}", "created", 0, 0,
		dbx.Params{"sdk": aiprovider.SDKLemmaryLocalAI})
	if err != nil || len(rows) == 0 {
		return err
	}
	settings, err := app.FindRecordById("app_settings", "appsettings0001")
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	row := rows[0]
	for _, extra := range rows[1:] {
		if settings != nil {
			for _, field := range []string{"extract_provider_id", "research_provider_id", "ocr_provider_id", "embedding_provider_id"} {
				if settings.GetString(field) == extra.Id {
					settings.Set(field, row.Id)
				}
			}
		}
		if err := app.Delete(extra); err != nil {
			return err
		}
	}
	row.Set("base_url", "")
	row.Set("api_key", "")
	if row.GetString("alias") == "Lemmary Local AI" && !aliasTaken(app, aiprovider.DefaultAlias(aiprovider.SDKLemmaryLocalAI)) {
		row.Set("alias", aiprovider.DefaultAlias(aiprovider.SDKLemmaryLocalAI))
	}
	if err := app.Save(row); err != nil {
		return err
	}
	if settings == nil {
		return nil
	}
	unbindRetiredLocalAI(settings, row.Id)
	return app.Save(settings)
}

func aliasTaken(app core.App, alias string) bool {
	_, err := app.FindFirstRecordByFilter(aiprovider.CollectionName, "alias = {:alias}", dbx.Params{"alias": alias})
	return err == nil
}

func unbindRetiredLocalAI(settings *core.Record, id string) {
	unbind := func(field, model string, keep func(string) bool) {
		if settings.GetString(field) == id && !keep(settings.GetString(model)) {
			settings.Set(field, "")
			settings.Set(model, "")
		}
	}
	none := func(string) bool { return false }
	serves := func(purpose aiprovider.ModelPurpose) func(string) bool {
		return func(model string) bool {
			return slices.ContainsFunc(aiprovider.BuiltInModels(purpose), func(m aiprovider.Model) bool { return m.ID == model })
		}
	}
	unbind("extract_provider_id", "extract_model", none)
	unbind("research_provider_id", "research_model", none)
	unbind("ocr_provider_id", "ocr_model", serves(aiprovider.PurposeOCR))
	before := settings.GetString("embedding_model")
	unbind("embedding_provider_id", "embedding_model", serves(aiprovider.PurposeEmbedding))
	if settings.GetString("embedding_model") != before {
		settings.Set("embedding_dims", 0)
	}
}
