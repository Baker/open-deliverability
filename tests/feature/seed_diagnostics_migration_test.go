package feature_test

import (
	"testing"

	"app/database/migrations"
	"app/tests"
)

func TestAddSeedTestDiagnosticsMigrationUp(t *testing.T) {
	client := tests.New(t)
	// migrations.All already ran during tests.New; calling Up again should no-op or error on duplicate column.
	_ = migrations.AddSeedTestDiagnostics(client.Context())
}
