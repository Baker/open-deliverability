package settings

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func scopeSelectionIDs(ctx context.Context, teamID int64) (groupIDs, ipIDs, domainIDs []int64, err error) {
	groupIDs, err = db.Table("listing_alert_scope_groups").WhereEq("team_id", teamID).Pluck[int64](ctx, "group_id")
	if err != nil {
		return nil, nil, nil, err
	}
	ipIDs, err = db.Table("listing_alert_scope_monitored_ips").WhereEq("team_id", teamID).Pluck[int64](ctx, "monitored_ip_id")
	if err != nil {
		return nil, nil, nil, err
	}
	domainIDs, err = db.Table("listing_alert_scope_monitored_domains").WhereEq("team_id", teamID).Pluck[int64](ctx, "monitored_domain_id")
	return groupIDs, ipIDs, domainIDs, err
}

func syncScopeSelections(ctx context.Context, teamID int64, groupIDs, ipIDs, domainIDs []int64) error {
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

func validateScopeIDs(ctx context.Context, teamID int64, groupIDs, ipIDs, domainIDs []int64) error {
	if len(groupIDs) > 0 {
		groups, err := model.Query[models.Group]().WhereEq("team_id", teamID).WhereIn("id", groupIDs).Get(ctx)
		if err != nil {
			return err
		}
		if len(groups) != len(groupIDs) {
			return errScopeOutOfTeam
		}
	}
	if len(ipIDs) > 0 {
		ips, err := model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).WhereIn("id", ipIDs).Get(ctx)
		if err != nil {
			return err
		}
		if len(ips) != len(ipIDs) {
			return errScopeOutOfTeam
		}
	}
	if len(domainIDs) > 0 {
		domains, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).WhereIn("id", domainIDs).Get(ctx)
		if err != nil {
			return err
		}
		if len(domains) != len(domainIDs) {
			return errScopeOutOfTeam
		}
	}
	return nil
}
