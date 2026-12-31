package commands

import (
	"context"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// BlocklistsZoneHealthDemo seeds deterministic zone-health rows for screenshots.
type BlocklistsZoneHealthDemo struct{}

func (*BlocklistsZoneHealthDemo) Name() string { return "blocklists:zone-health-demo" }
func (*BlocklistsZoneHealthDemo) Description() string {
	return "Seed zone-health states on the admin blocklists page for local screenshots"
}

func (*BlocklistsZoneHealthDemo) Run(ctx context.Context, c *console.Console) error {
	if config.From(ctx).App.Env != config.Local {
		return fmt.Errorf("blocklists:zone-health-demo only runs when APP_ENV is local")
	}
	now := date.Now(ctx)
	type row struct {
		zone   string
		kind   string
		status string
		reason *string
		skip   bool
		off    bool
	}
	clean := models.ZoneHealthReasonClean
	timeout := models.ZoneHealthReasonTimeout
	errReason := models.ZoneHealthReasonError
	policy := models.ZoneHealthReasonPolicy
	wildcard := models.ZoneHealthReasonWildcard
	scenarios := []row{
		{zone: "zen.spamhaus.org", kind: "ipv4", status: models.ZoneHealthHealthy},
		{zone: "zen.spamhaus.org", kind: "ipv6", status: models.ZoneHealthHealthy},
		{zone: "dnsbl.dronebl.org", kind: "ipv4", status: models.ZoneHealthUnhealthy, reason: &wildcard},
		{zone: "bl.spamcop.net", kind: "ipv4", status: models.ZoneHealthUnhealthy, reason: &clean},
		{zone: "b.barracudacentral.org", kind: "ipv4", status: models.ZoneHealthUnhealthy, reason: &timeout},
		{zone: "psbl.surriel.com", kind: "ipv4", status: models.ZoneHealthUnhealthy, reason: &errReason},
		{zone: "multi.uribl.com", kind: "domain", status: models.ZoneHealthUnhealthy, reason: &policy},
		{zone: "multi.surbl.org", kind: "domain", status: models.ZoneHealthUnknown},
		{zone: "dbl.spamhaus.org", kind: "domain", off: true},
		{zone: "black.mail.abusix.zone", kind: "ipv4", skip: true},
	}
	for _, scenario := range scenarios {
		list, err := model.Query[models.Blocklist]().WhereEq("zone", scenario.zone).WhereEq("kind", scenario.kind).First(ctx)
		if err != nil {
			return err
		}
		values := db.Values{
			"zone_health_status":    scenario.status,
			"zone_health_reason":    scenario.reason,
			"zone_health_tested_at": nil,
		}
		if scenario.status != models.ZoneHealthUnknown && !scenario.skip {
			values["zone_health_tested_at"] = now
		}
		if scenario.off {
			values["enabled"] = false
		}
		if scenario.skip {
			values["enabled"] = true
			values["query_zone"] = nil
		}
		if err := model.Update(ctx, &list, values); err != nil {
			return err
		}
	}
	c.Success("Zone-health demo rows updated.")
	return nil
}
