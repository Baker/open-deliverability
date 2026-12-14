package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGroupsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "groups", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Unique("team_id", "name")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "group_monitored_ip", func(table *schema.Blueprint) {
		table.ForeignID("group_id").Constrained().CascadeOnDelete()
		table.ForeignID("monitored_ip_id").Constrained().CascadeOnDelete()

		table.Unique("group_id", "monitored_ip_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "group_monitored_domain", func(table *schema.Blueprint) {
		table.ForeignID("group_id").Constrained().CascadeOnDelete()
		table.ForeignID("monitored_domain_id").Constrained().CascadeOnDelete()

		table.Unique("group_id", "monitored_domain_id")
	})
}
