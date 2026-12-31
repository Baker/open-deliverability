package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// CreateSeedLinkListings stores per-host DNSBL results for seed-test link blocklist scans.
func CreateSeedLinkListings(ctx context.Context) error {
	if err := schema.Alter(ctx, "seed_tests", func(table *schema.Blueprint) {
		table.Timestamp("link_blocklist_scanned_at").Nullable()
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "seed_link_listings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("seed_test_id").Constrained().CascadeOnDelete()
		table.String("host")
		table.String("lookup_target")
		table.ForeignID("blocklist_id").Constrained()
		table.String("status")
		table.String("return_code").Nullable()
		table.String("error_category").Nullable()
		table.String("note").Nullable()
		table.Integer("duration_ms").Default(0)
		table.Timestamp("checked_at")
		table.Timestamps()
		table.Unique("seed_test_id", "host", "blocklist_id", "lookup_target")
	})
}
