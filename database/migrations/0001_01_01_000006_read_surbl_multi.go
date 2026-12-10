package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func readSURBLMulti(ctx context.Context) error {
	lists, err := model.Query[models.Blocklist]().WhereEq("zone", "multi.surbl.org").Get(ctx)
	if err != nil {
		return err
	}
	for _, list := range lists {
		if _, err := db.Table("blocklist_checks").
			WhereEq("blocklist_id", list.ID).
			WhereEq("return_code", "127.0.0.1").
			WhereEq("status", "listed").
			Update(ctx, db.Values{"status": "error"}); err != nil {
			return err
		}
	}
	return recomputeDomainStatus(ctx)
}
