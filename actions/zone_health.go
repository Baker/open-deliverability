package actions

import (
	"context"
	"net/netip"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/catalog"
	"app/dnsbl"
	"app/dnsbl/resolvers"
	"app/models"
)

func SkipsZoneHealth(list models.Blocklist) bool {
	if !list.Enabled {
		return true
	}
	if catalog.KeyRequired(list.Zone) && queryZoneText(list.QueryZone) == "" {
		return true
	}
	return false
}

// ClassifyZoneHealthProbes maps positive and negative lookup results to zone-health status.
func ClassifyZoneHealthProbes(zone string, positive, negative dnsbl.Result) (status string, reason *string) {
	if positive.Status == dnsbl.Listed {
		if negative.Status == dnsbl.Listed {
			value := models.ZoneHealthReasonWildcard
			return models.ZoneHealthUnhealthy, &value
		}
		if negative.Status != dnsbl.Clean {
			value := models.ZoneHealthReasonWildcardUncheck
			return models.ZoneHealthHealthy, &value
		}
	}
	return ClassifyZoneHealth(zone, positive)
}

// ClassifyZoneHealth maps a lookup result to zone-health status and reason.
func ClassifyZoneHealth(zone string, outcome dnsbl.Result) (status string, reason *string) {
	switch outcome.Status {
	case dnsbl.Listed:
		return models.ZoneHealthHealthy, nil
	case dnsbl.Clean:
		value := models.ZoneHealthReasonClean
		return models.ZoneHealthUnhealthy, &value
	case dnsbl.Error:
		value := classifyZoneHealthError(zone, outcome)
		return models.ZoneHealthUnhealthy, &value
	default:
		value := models.ZoneHealthReasonError
		return models.ZoneHealthUnhealthy, &value
	}
}

func classifyZoneHealthError(zone string, outcome dnsbl.Result) string {
	if outcome.Error == "timed out" {
		return models.ZoneHealthReasonTimeout
	}
	if resolvers.Note(zone, outcome.ReturnCode) == "query blocked" {
		return models.ZoneHealthReasonPolicy
	}
	if policyReturnCode(outcome.ReturnCode) {
		return models.ZoneHealthReasonPolicy
	}
	return models.ZoneHealthReasonError
}

func policyReturnCode(code string) bool {
	addr, err := netip.ParseAddr(strings.TrimSpace(code))
	if err != nil || !addr.Is4() {
		return false
	}
	b := addr.As4()
	return b[0] == 127 && b[1] == 255 && b[2] == 255
}

// ProbeZoneHealth runs the positive and negative probes for one list and stores the result.
func ProbeZoneHealth(ctx context.Context, list *models.Blocklist) error {
	if SkipsZoneHealth(*list) {
		return model.Update(ctx, list, db.Values{
			"zone_health_status":    models.ZoneHealthUnknown,
			"zone_health_reason":    nil,
			"zone_health_tested_at": nil,
		})
	}
	target := catalog.RepairTestTarget(list.Zone, list.Kind, list.TestTarget)
	if target != strings.TrimSpace(list.TestTarget) {
		if err := model.Update(ctx, list, db.Values{"test_target": target}); err != nil {
			return err
		}
		list.TestTarget = target
	}
	positive := QueryZoneHealthProbe(ctx, *list, target)
	negative := dnsbl.Result{Status: dnsbl.Clean}
	if positive.Status == dnsbl.Listed {
		negative = QueryZoneHealthProbe(ctx, *list, catalog.NegativeTestTarget(list.Zone, list.Kind))
	}
	status, reason := ClassifyZoneHealthProbes(list.Zone, positive, negative)
	now := date.Now(ctx)
	values := db.Values{
		"zone_health_status":    status,
		"zone_health_reason":    reason,
		"zone_health_tested_at": now,
	}
	if list.TestTarget == "" {
		values["test_target"] = target
	}
	return model.Update(ctx, list, values)
}

// CheckZoneHealth probes every enabled list and stores zone-health status.
func CheckZoneHealth(ctx context.Context) error {
	lists, err := model.Query[models.Blocklist]().Get(ctx)
	if err != nil {
		return err
	}
	for _, list := range lists {
		if SkipsZoneHealth(list) {
			continue
		}
		if err := ProbeZoneHealth(ctx, &list); err != nil {
			return err
		}
	}
	return nil
}
