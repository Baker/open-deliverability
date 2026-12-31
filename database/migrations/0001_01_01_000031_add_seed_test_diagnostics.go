package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// AddSeedTestDiagnostics adds versioned ingest diagnostics on seed tests (link hosts, extensible later).
func AddSeedTestDiagnostics(ctx context.Context) error {
	return schema.Alter(ctx, "seed_tests", func(table *schema.Blueprint) {
		table.JSON("diagnostics").Nullable()
	})
}
