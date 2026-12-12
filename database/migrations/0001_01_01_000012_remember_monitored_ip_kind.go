package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/dnsbl"
	"app/models"
)

func rememberMonitoredIPKind(ctx context.Context) error {
	if err := schema.Alter(ctx, "monitored_ips", func(table *schema.Blueprint) {
		table.String("kind").Default("")
	}); err != nil {
		return err
	}
	// A check loads the lists for one family. Kind and enabled are the whole filter.
	if err := schema.Alter(ctx, "blocklists", func(table *schema.Blueprint) {
		table.Index("kind", "enabled")
	}); err != nil {
		return err
	}

	ips, err := model.Query[models.MonitoredIP]().Get(ctx)
	if err != nil {
		return err
	}
	for _, ip := range ips {
		kind, err := dnsbl.IPKind(ip.Address)
		if err != nil {
			return err
		}
		if _, err := db.Table("monitored_ips").WhereEq("id", ip.ID).Update(ctx, db.Values{"kind": kind}); err != nil {
			return err
		}
	}
	return nil
}
