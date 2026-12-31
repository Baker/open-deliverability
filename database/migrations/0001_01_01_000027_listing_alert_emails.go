package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func listingAlertEmails(ctx context.Context) error {
	if err := schema.Alter(ctx, "teams", func(table *schema.Blueprint) {
		table.Boolean("listing_alert_emails").Default(true)
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "listing_events", func(table *schema.Blueprint) {
		table.Timestamp("notified_at").Nullable()
		table.Index("notified_at")
	})
}
