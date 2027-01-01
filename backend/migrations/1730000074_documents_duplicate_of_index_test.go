package migrations

import (
	"strings"
	"testing"
)

func TestDuplicateOfIndexServesTheDuplicateLookup(t *testing.T) {
	app := bootMigratedApp(t)

	for range 2 {
		if err := addDuplicateOfIndex(app); err != nil {
			t.Fatalf("addDuplicateOfIndex on an already-migrated app: %v", err)
		}
	}
	var plan []struct {
		Detail string `db:"detail"`
	}
	if err := app.DB().NewQuery(`EXPLAIN QUERY PLAN SELECT c.id FROM documents c WHERE c.duplicate_of != ''`).All(&plan); err != nil {
		t.Fatal(err)
	}
	if len(plan) != 1 || !strings.Contains(plan[0].Detail, duplicateOfIndex) {
		t.Fatalf("plan = %+v, want it to use %s", plan, duplicateOfIndex)
	}
}
