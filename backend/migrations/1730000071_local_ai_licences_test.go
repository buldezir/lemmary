package migrations

import (
	"testing"

	"lemmary/backend/internal/localai"
)

func TestLocalAILicenceAcceptanceIsRecorded(t *testing.T) {
	app := bootMigratedApp(t)

	if ok, err := localai.Accepted(app, localai.LicenceGemma); err != nil || ok {
		t.Fatalf("accepted before accepting: %v, %v", ok, err)
	}
	for range 2 {
		if err := localai.Accept(app, localai.LicenceGemma, "admin@example.com"); err != nil {
			t.Fatalf("accept: %v", err)
		}
	}
	if ok, err := localai.Accepted(app, localai.LicenceGemma); err != nil || !ok {
		t.Fatalf("accepted = %v, %v; want true", ok, err)
	}
	if ok, _ := localai.Accepted(app, localai.LicenceOCRia); ok {
		t.Fatal("accepting Gemma accepted OCRia too")
	}
	n, err := app.CountRecords(localai.LicenceCollection)
	if err != nil || n != 1 {
		t.Fatalf("records = %d, %v; want one: accepting twice is idempotent", n, err)
	}
}
