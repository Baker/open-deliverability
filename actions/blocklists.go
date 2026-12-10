package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/dnsbl"
	"app/models"
	"app/services"
)

func CheckIP(ctx context.Context, ip *models.MonitoredIP) error {
	return checkTarget(ctx, "ip", ip.Address, ip)
}

func CheckDomain(ctx context.Context, domain *models.MonitoredDomain) error {
	return checkTarget(ctx, "domain", domain.Domain, domain)
}

func checkTarget(ctx context.Context, kind, target string, parent any) error {
	lists, err := model.Query[models.Blocklist]().WhereEq("kind", kind).WhereEq("enabled", true).Get(ctx)
	if err != nil {
		return err
	}

	statuses := make([]string, 0, len(lists))
	now := date.Now(ctx)
	for _, list := range lists {
		result := dnsbl.Query(ctx, services.From(ctx).DNS, kind, list.Zone, target)
		statuses = append(statuses, result.Status)
		check := models.BlocklistCheck{
			BlocklistID: list.ID,
			Status:      result.Status,
			CheckedAt:   now,
		}
		if result.ReturnCode != "" {
			check.ReturnCode = &result.ReturnCode
		}
		if err := createCheck(ctx, parent, &check); err != nil {
			return err
		}
	}

	rollup := dnsbl.Rollup(statuses)
	switch record := parent.(type) {
	case *models.MonitoredIP:
		return model.Update(ctx, record, db.Values{"last_status": rollup})
	case *models.MonitoredDomain:
		return model.Update(ctx, record, db.Values{"last_status": rollup})
	default:
		return nil
	}
}

func createCheck(ctx context.Context, parent any, check *models.BlocklistCheck) error {
	switch record := parent.(type) {
	case *models.MonitoredIP:
		return model.CreateRelated(ctx, record, "checks", check)
	case *models.MonitoredDomain:
		return model.CreateRelated(ctx, record, "checks", check)
	default:
		return model.Create(ctx, check)
	}
}
