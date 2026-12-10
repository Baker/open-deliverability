package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDeliverabilityTables(ctx context.Context) error {
	if err := schema.Create(ctx, "teams", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_admin").Default(false)
		table.ForeignID("current_team_id").Nullable().References("teams").NullOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "blocklists", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("zone").Unique()
		table.String("kind")
		table.Boolean("enabled").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "monitored_ips", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.String("label").Default("")
		table.String("address")
		table.String("last_status").Default("unknown")
		table.Timestamps()
		table.Index("team_id", "last_status")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "monitored_domains", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.String("label").Default("")
		table.String("domain")
		table.String("last_status").Default("unknown")
		table.Timestamps()
		table.Index("team_id", "last_status")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "blocklist_checks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("blocklist_id").Constrained().CascadeOnDelete()
		table.Morphs("target")
		table.String("status")
		table.String("return_code").Nullable()
		table.Timestamp("checked_at")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "seed_inboxes", func(table *schema.Blueprint) {
		table.ID()
		table.String("provider")
		table.String("address")
		table.String("host")
		table.Integer("port")
		table.String("encryption")
		table.String("username")
		table.Text("password")
		table.JSON("folders")
		table.Boolean("active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "seed_addresses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Unique().Constrained().CascadeOnDelete()
		table.String("address").Unique()
		table.Boolean("active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "seed_tests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.ForeignID("seed_address_id").Constrained().CascadeOnDelete()
		table.String("message_id")
		table.String("from_address").Default("")
		table.String("subject").Default("")
		table.Timestamp("received_at")
		table.JSON("headers")
		table.JSON("authentication_results")
		table.Text("text_preview").Nullable()
		table.String("status")
		table.Timestamps()
		table.Unique("message_id", "seed_address_id")
		table.Index("team_id", "created_at")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "seed_placements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("seed_test_id").Constrained().CascadeOnDelete()
		table.ForeignID("seed_inbox_id").Constrained().CascadeOnDelete()
		table.String("status")
		table.String("folder").Nullable()
		table.JSON("metadata")
		table.JSON("headers")
		table.Timestamp("checked_at").Nullable()
		table.Timestamps()
		table.Unique("seed_test_id", "seed_inbox_id")
	})
}
