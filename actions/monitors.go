package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

const MaxMonitorsPerTeam = 65536

const MaxAvailableGroupMonitors = 500

func TeamIPCount(ctx context.Context, teamID int64) (int, error) {
	return model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).Count(ctx)
}

func TeamDomainCount(ctx context.Context, teamID int64) (int, error) {
	return model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).Count(ctx)
}

func TeamHasIP(ctx context.Context, teamID int64, address string) (bool, error) {
	return model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).WhereEq("address", address).Exists(ctx)
}

func TeamHasDomain(ctx context.Context, teamID int64, domain string) (bool, error) {
	return model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).WhereEq("domain", domain).Exists(ctx)
}
