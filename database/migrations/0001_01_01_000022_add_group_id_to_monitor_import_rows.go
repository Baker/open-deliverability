package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGroupIDToMonitorImportRows(ctx context.Context) error {
	return schema.Alter(ctx, "monitor_import_rows", func(table *schema.Blueprint) {
		table.ForeignID("group_id").Nullable()
	})
}
