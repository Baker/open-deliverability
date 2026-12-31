package actions

import (
	"context"
	"log/slog"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/dnshealth"
	"app/models"
	"app/services"
)

func CheckIPReverseDNS(ctx context.Context, ip *models.MonitoredIP) error {
	result := dnshealth.CheckReverseDNS(ctx, services.From(ctx).DNSRecords, ip.Address)
	if result.Raw.Err != nil {
		slog.ErrorContext(ctx, "Reverse DNS check failed.", "monitored_ip", ip.ID, "stage", result.Raw.FailedStage, "error", result.Raw.Err)
	}
	now := date.Now(ctx)

	existing, err := model.Query[models.IPReverseDNS]().
		WhereEq("monitored_ip_id", ip.ID).
		First(ctx)
	if db.IsNotFound(err) {
		row := models.IPReverseDNS{
			MonitoredIPID: ip.ID,
			CheckedAt:     now,
			Result:        db.NewJSON(result),
		}
		return model.Create(ctx, &row)
	}
	if err != nil {
		return err
	}

	existing.CheckedAt = now
	existing.Result = db.NewJSON(result)
	return model.Save(ctx, &existing)
}
