package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addListingEventSource(ctx context.Context) error {
	return schema.Alter(ctx, "listing_events", func(table *schema.Blueprint) {
		table.String("source").Default("backfill")
	})
}
