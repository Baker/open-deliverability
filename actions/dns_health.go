package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/dnshealth"
	"app/models"
	"app/services"
)

func CheckDomainDNSHealth(ctx context.Context, domain *models.MonitoredDomain) error {
	checks := dnshealth.Check(ctx, services.From(ctx).DNSRecords, domain.Domain)
	now := date.Now(ctx)

	existing, err := model.Query[models.DomainDNSHealth]().
		WhereEq("monitored_domain_id", domain.ID).
		First(ctx)
	if db.IsNotFound(err) {
		row := models.DomainDNSHealth{
			MonitoredDomainID: domain.ID,
			CheckedAt:         now,
			Checks:            db.NewJSON(checks),
		}
		return model.Create(ctx, &row)
	}
	if err != nil {
		return err
	}

	checks = models.MergeDNSHealthChecks(existing.Checks.V, existing.CheckedAt, checks)
	existing.CheckedAt = now
	existing.Checks = db.NewJSON(checks)
	return model.Save(ctx, &existing)
}
