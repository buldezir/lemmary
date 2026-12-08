package localai

import (
	"database/sql"
	"errors"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"
)

// LicenceCollection records who accepted which terms. It lives in pb_data,
// unlike the downloads, so it is backed up and survives a recreated container.
const LicenceCollection = "local_ai_licences"

// Accepted reports whether the current version of a licence has been accepted.
// A new version, or a changed text, asks again.
func Accepted(app core.App, id Licence) (bool, error) {
	t, ok := FindTerms(id)
	if !ok {
		return false, nil
	}
	_, err := app.FindFirstRecordByFilter(LicenceCollection,
		"licence = {:licence} && version = {:version} && text_sha256 = {:sha}",
		dbx.Params{"licence": string(t.ID), "version": t.Version, "sha": t.SHA256})
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// Accept records that by accepted the current terms of a licence.
func Accept(app core.App, id Licence, by string) error {
	t, ok := FindTerms(id)
	if !ok {
		return errors.New("unknown licence")
	}
	if done, err := Accepted(app, id); err != nil || done {
		return err
	}
	collection, err := app.FindCollectionByNameOrId(LicenceCollection)
	if err != nil {
		return err
	}
	record := core.NewRecord(collection)
	record.Set("licence", string(t.ID))
	record.Set("version", t.Version)
	record.Set("text_sha256", t.SHA256)
	record.Set("url", t.URL)
	record.Set("accepted_by", by)
	record.Set("accepted_at", types.NowDateTime())
	return app.Save(record)
}
