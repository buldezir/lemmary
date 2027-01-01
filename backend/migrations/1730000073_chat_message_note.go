package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// What the model was told beside a question, so a later turn replays the
// question as it was sent. See the field comment in internal/chat/collection.go,
// the definition a fresh install uses.
func init() {
	m.Register(addChatMessageNoteField, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("chat_messages")
		if err != nil {
			return nil
		}
		collection.Fields.RemoveByName("note")
		return app.Save(collection)
	})
}

func addChatMessageNoteField(app core.App) error {
	collection, err := app.FindCollectionByNameOrId("chat_messages")
	if err != nil {
		return err
	}
	if collection.Fields.GetByName("note") != nil {
		return nil
	}
	collection.Fields.Add(&core.TextField{Name: "note", Max: 2000})
	return app.Save(collection)
}
