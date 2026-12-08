package migrations

import (
	"database/sql"
	"errors"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"

	"lemmary/backend/internal/localai"
)

// local_ai_licences records which model licences an admin accepted for the
// built-in Lemmary Engine provider. No API rules: only the app's own handlers read
// and write it.
func init() {
	m.Register(createLocalAILicences, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId(localai.LicenceCollection)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return app.Delete(collection)
	})
}

func createLocalAILicences(app core.App) error {
	if _, err := app.FindCollectionByNameOrId(localai.LicenceCollection); err == nil {
		return nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	collection := core.NewBaseCollection(localai.LicenceCollection)
	collection.Fields.Add(
		&core.TextField{Name: "licence", Required: true, Max: 40},
		&core.TextField{Name: "version", Max: 40},
		&core.TextField{Name: "text_sha256", Max: 64},
		&core.URLField{Name: "url"},
		&core.TextField{Name: "accepted_by", Max: 255},
		&core.DateField{Name: "accepted_at"},
	)
	return app.Save(collection)
}
