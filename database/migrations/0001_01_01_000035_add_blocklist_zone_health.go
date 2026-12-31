package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/catalog"
)

type blocklistZoneRow struct {
	ID         int64  `db:"id"`
	Zone       string `db:"zone"`
	Kind       string `db:"kind"`
	TestTarget string `db:"test_target"`
}

func addBlocklistZoneHealth(ctx context.Context) error {
	if err := schema.Alter(ctx, "blocklists", func(table *schema.Blueprint) {
		table.String("test_target").Default("")
		table.String("zone_health_status").Default("unknown")
		table.String("zone_health_reason").Nullable()
		table.Timestamp("zone_health_tested_at").Nullable()
	}); err != nil {
		return err
	}

	var rows []blocklistZoneRow
	if err := db.Table("blocklists").Select("id", "zone", "kind", "test_target").GetInto(ctx, &rows); err != nil {
		return err
	}
	for _, row := range rows {
		target := catalog.RepairTestTarget(row.Zone, row.Kind, row.TestTarget)
		if _, err := db.Table("blocklists").WhereEq("id", row.ID).Update(ctx, db.Values{"test_target": target}); err != nil {
			return err
		}
	}
	return nil
}
