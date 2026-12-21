package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDismissedImportIDsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("dismissed_ip_import_id").Nullable()
		table.ForeignID("dismissed_domain_import_id").Nullable()
	})
}
