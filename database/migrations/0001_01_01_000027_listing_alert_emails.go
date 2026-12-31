package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func listingAlertEmails(ctx context.Context) error {
	if err := schema.Alter(ctx, "teams", func(table *schema.Blueprint) {
		table.Boolean("listing_alert_emails").Default(true)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "listing_events", func(table *schema.Blueprint) {
		table.Timestamp("notified_at").Nullable()
		table.Timestamp("digest_sent_at").Nullable()
		table.Index("notified_at")
		table.Index("digest_sent_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "listing_sync_watermarks", func(table *schema.Blueprint) {
		table.ID()
		table.String("target_type")
		table.ForeignID("target_id")
		table.ForeignID("blocklist_id").Constrained().CascadeOnDelete()
		table.ForeignID("last_synced_check_id")
		table.Timestamp("last_synced_at")
		table.Timestamps()
		table.Unique("target_type", "target_id", "blocklist_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "listing_alert_recipient_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("listing_event_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamp("sent_at").Nullable()
		table.Integer("attempts").Default(0)
		table.Text("last_error").Nullable()
		table.Timestamps()
		table.Unique("listing_event_id", "user_id")
		table.Index("user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "listing_alert_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.String("target_type")
		table.ForeignID("target_id")
		table.ForeignID("blocklist_id").Constrained().CascadeOnDelete()
		table.String("last_state")
		table.Timestamp("delivered_at")
		table.Timestamps()
		table.Unique("target_type", "target_id", "blocklist_id")
		table.Index("delivered_at")
	}); err != nil {
		return err
	}

	if _, err := db.From(ctx).ExecContext(ctx, `UPDATE listing_events SET notified_at = CURRENT_TIMESTAMP, digest_sent_at = CURRENT_TIMESTAMP WHERE notified_at IS NULL`); err != nil {
		return err
	}
	_, err := db.From(ctx).ExecContext(ctx, `
		INSERT INTO listing_sync_watermarks (target_type, target_id, blocklist_id, last_synced_check_id, last_synced_at, created_at, updated_at)
		SELECT target_type, target_id, blocklist_id, MAX(id), MAX(checked_at), CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM blocklist_checks
		GROUP BY target_type, target_id, blocklist_id`)
	return err
}
