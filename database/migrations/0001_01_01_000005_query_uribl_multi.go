package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/dnsbl"
	"app/models"
)

func queryURIBLMulti(ctx context.Context) error {
	if _, err := db.Table("blocklists").WhereEq("zone", "black.uribl.com").Update(ctx, db.Values{"zone": "multi.uribl.com"}); err != nil {
		return err
	}

	var ids []int64
	err := db.Table("blocklists").WhereEq("zone", "multi.uribl.com").Select("id").GetInto(ctx, &ids)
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

func recomputeDomainStatus(ctx context.Context) error {
	domains, err := model.Query[models.MonitoredDomain]().Get(ctx)
	if err != nil {
		return err
	}
	for _, domain := range domains {
		checks, err := model.Query[models.BlocklistCheck]().
			WhereEq("target_type", domain.MorphName()).
			WhereEq("target_id", domain.ID).
			Get(ctx)
		if err != nil {
			return err
		}
		if len(checks) == 0 {
			continue
		}
		current := actions.CurrentChecks(checks)
		statuses := make([]string, len(current))
		for i, check := range current {
			statuses[i] = check.Status
		}
		if domain.LastStatus == dnsbl.Rollup(statuses) {
			continue
		}
		if err := model.Update(ctx, &domain, db.Values{"last_status": dnsbl.Rollup(statuses)}); err != nil {
			return err
		}
	}
	return nil
}
