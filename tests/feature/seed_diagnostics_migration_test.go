package feature_test

import (
	"testing"

	"app/database/migrations"
	"app/tests"
)

func TestAddSeedTestDiagnosticsMigrationUp(t *testing.T) {
	client := tests.New(t)
	err := migrations.AddSeedTestDiagnostics(client.Context())
	if err == nil {
		t.Fatal("expected error re-applying diagnostics column migration on already-migrated schema")
	}
	if err.Error() == "" {
		t.Fatal("expected non-empty migration error")
	}
}
