package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func listingAlertScope(ctx context.Context) error {
	if err := schema.Alter(ctx, "teams", func(table *schema.Blueprint) {
		table.String("listing_alert_scope").Default("all")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "listing_alert_scope_groups", func(table *schema.Blueprint) {
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.ForeignID("group_id").Constrained().CascadeOnDelete()
		table.Unique("team_id", "group_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "listing_alert_scope_monitored_ips", func(table *schema.Blueprint) {
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.ForeignID("monitored_ip_id").Constrained().CascadeOnDelete()
		table.Unique("team_id", "monitored_ip_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "listing_alert_scope_monitored_domains", func(table *schema.Blueprint) {
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.ForeignID("monitored_domain_id").Constrained().CascadeOnDelete()
		table.Unique("team_id", "monitored_domain_id")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "listing_alert_deliveries", func(table *schema.Blueprint) {
		table.ForeignID("announced_listing_event_id").Nullable().References("listing_events").NullOnDelete()
	})
}
