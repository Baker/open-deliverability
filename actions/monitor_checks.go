package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// MaxMonitorListingChecks bounds listing history loaded on monitor show pages.
const MaxMonitorListingChecks = 4096

func MonitorListingChecks(ctx context.Context, kind string, monitorID int64) ([]models.BlocklistCheck, error) {
	ids, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", kind).
		WhereEq("target_id", monitorID).
		Latest("checked_at").
		OrderByDesc("id").
		Limit(MaxMonitorListingChecks).
		Pluck[int64](ctx, "id")
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}
	return model.Query[models.BlocklistCheck]().
		With("blocklist").
		WhereIn("id", ids).
		Oldest("checked_at").
		OrderBy("id").
		Get(ctx)
}

func DeleteMonitorChecks(ctx context.Context, kind string, monitorID int64) error {
	_, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", kind).
		WhereEq("target_id", monitorID).
		Delete(ctx)
	return err
}
