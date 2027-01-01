package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

const duplicateOfIndex = "idx_documents_duplicate_of"

// Every agent search asks which documents are possible duplicates. The column
// sits behind the OCR text in each row, so without the index the answer costs
// reading the whole archive's text.
func init() {
	m.Register(addDuplicateOfIndex, func(app core.App) error {
		documents, err := app.FindCollectionByNameOrId("documents")
		if err != nil {
			return nil
		}
		documents.RemoveIndex(duplicateOfIndex)
		return app.Save(documents)
	})
}

func addDuplicateOfIndex(app core.App) error {
	documents, err := app.FindCollectionByNameOrId("documents")
	if err != nil {
		return err
	}
	documents.AddIndex(duplicateOfIndex, false, "duplicate_of", "duplicate_of != ''")
	return app.Save(documents)
}
