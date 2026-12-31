package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIPReverseDNSTable(ctx context.Context) error {
	return schema.Create(ctx, "ip_reverse_dns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("monitored_ip_id").Unique().Constrained().CascadeOnDelete()
		table.Timestamp("checked_at")
		table.JSON("result")
		table.Timestamps()
	})
}
