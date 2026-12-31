package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/catalog"
)

type blocklistTestTargetRow struct {
	ID         int64  `db:"id"`
	Zone       string `db:"zone"`
	Kind       string `db:"kind"`
	TestTarget string `db:"test_target"`
}

func repairBlocklistTestTargets(ctx context.Context) error {
	var rows []blocklistTestTargetRow
	if err := db.Table("blocklists").Select("id", "zone", "kind", "test_target").GetInto(ctx, &rows); err != nil {
		return err
	}
	for _, row := range rows {
		want := catalog.RepairTestTarget(row.Zone, row.Kind, row.TestTarget)
		if want == row.TestTarget {
			continue
		}
		if _, err := db.Table("blocklists").WhereEq("id", row.ID).Update(ctx, db.Values{"test_target": want}); err != nil {
			return err
		}
	}
	return nil
}
