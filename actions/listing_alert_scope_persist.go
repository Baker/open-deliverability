package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func SaveTeamListingAlertScope(ctx context.Context, team *models.Team, groupIDs, ipIDs, domainIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Save(ctx, team); err != nil {
			return err
		}
		return syncListingAlertScopeSelections(ctx, team.ID, groupIDs, ipIDs, domainIDs)
	})
}

func syncListingAlertScopeSelections(ctx context.Context, teamID int64, groupIDs, ipIDs, domainIDs []int64) error {
	tables := []struct {
		name   string
		column string
		ids    []int64
	}{
		{"listing_alert_scope_groups", "group_id", groupIDs},
		{"listing_alert_scope_monitored_ips", "monitored_ip_id", ipIDs},
		{"listing_alert_scope_monitored_domains", "monitored_domain_id", domainIDs},
	}
	for _, table := range tables {
		if _, err := db.Table(table.name).WhereEq("team_id", teamID).Delete(ctx); err != nil {
			return err
		}
		for _, id := range table.ids {
			values := db.Values{"team_id": teamID, table.column: id}
			if err := db.Table(table.name).Insert(ctx, values); err != nil {
				return err
			}
		}
	}
	return nil
}
