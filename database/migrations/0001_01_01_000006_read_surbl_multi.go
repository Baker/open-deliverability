package migrations

import (
	"context"

	"go.laravel.com/db"
)

func readSURBLMulti(ctx context.Context) error {
	var ids []int64
	err := db.Table("blocklists").WhereEq("zone", "multi.surbl.org").Select("id").GetInto(ctx, &ids)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := db.Table("blocklist_checks").
			WhereEq("blocklist_id", id).
			WhereEq("return_code", "127.0.0.1").
			WhereEq("status", "listed").
			Update(ctx, db.Values{"status": "error"}); err != nil {
			return err
		}
	}
	return recomputeDomainStatus(ctx)
}
