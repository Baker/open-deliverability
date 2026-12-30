package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

func QueueMonitorImport(ctx context.Context, imp *models.MonitorImport, label string, groupIDs []int64) (bool, error) {
	updated, err := db.Table("monitor_imports").
		WhereEq("id", imp.ID).
		WhereEq("team_id", imp.TeamID).
		WhereEq("status", ImportDraft).
		Update(ctx, db.Values{
			"label":      label,
			"group_ids":  db.NewJSON(groupIDs),
			"status":     ImportQueued,
			"updated_at": date.Now(ctx),
		})
	if err != nil {
		return false, err
	}
	return updated == 1, nil
}
