package migrations

import "testing"

func TestChatMessageNoteMigrationIsIdempotent(t *testing.T) {
	app := bootMigratedApp(t)

	for range 2 {
		if err := addChatMessageNoteField(app); err != nil {
			t.Fatalf("addChatMessageNoteField on an already-migrated app: %v", err)
		}
	}
	collection, err := app.FindCollectionByNameOrId("chat_messages")
	if err != nil {
		t.Fatalf("chat_messages collection: %v", err)
	}
	if collection.Fields.GetByName("note") == nil {
		t.Fatal("chat_messages has no note field")
	}
}
