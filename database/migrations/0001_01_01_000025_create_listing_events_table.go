package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createListingEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "listing_events", func(table *schema.Blueprint) {
		table.ID()
		table.String("target_type")
		table.ForeignID("target_id")
		table.ForeignID("blocklist_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.Timestamp("occurred_at")
		table.Timestamp("detected_at")
		table.Timestamps()

		table.Unique("target_type", "target_id", "blocklist_id", "kind", "occurred_at")
		table.Index("target_type", "target_id", "occurred_at")
	})
}
