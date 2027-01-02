package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// MaxMonitorListingChecks bounds listing history loaded on monitor show pages.
const MaxMonitorListingChecks = 4096

func MonitorListingChecks(ctx context.Context, kind string, monitorID int64) ([]models.BlocklistCheck, error) {
	checks, err := model.Query[models.BlocklistCheck]().
		With("blocklist").
		WhereEq("target_type", kind).
		WhereEq("target_id", monitorID).
		Latest("checked_at").
		OrderByDesc("id").
		Limit(MaxMonitorListingChecks).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	for i, j := 0, len(checks)-1; i < j; i, j = i+1, j-1 {
		checks[i], checks[j] = checks[j], checks[i]
	}
	return checks, nil
}

func DeleteMonitorChecks(ctx context.Context, kind string, monitorID int64) error {
	_, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", kind).
		WhereEq("target_id", monitorID).
		Delete(ctx)
	return err
}
