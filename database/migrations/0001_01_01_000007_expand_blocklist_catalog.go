package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/database/seeders"
)

func expandBlocklistCatalog(ctx context.Context) error {
	if err := schema.Alter(ctx, "blocklists", func(table *schema.Blueprint) {
		table.DropUnique("blocklists_zone_unique")
		table.Unique("zone", "kind")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "blocklist_checks", func(table *schema.Blueprint) {
		table.Integer("duration_ms").Default(0)
		table.Text("error").Nullable()
	}); err != nil {
		return err
	}
	return seeders.Blocklists(ctx)
}
