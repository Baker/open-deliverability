package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDomainDNSHealthTable(ctx context.Context) error {
	return schema.Create(ctx, "domain_dns_health", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("monitored_domain_id").Unique().Constrained().CascadeOnDelete()
		table.Timestamp("checked_at")
		table.JSON("checks")
		table.Timestamps()
	})
}
