package jobs

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type CheckDNSHealth struct {
	MonitoredDomainID *int64
}

func (CheckDNSHealth) JobOptions() queue.Options {
	return queue.Options{Timeout: 10 * time.Minute}
}

func (j CheckDNSHealth) Handle(ctx context.Context) error {
	if j.MonitoredDomainID != nil {
		domain, err := model.Find[models.MonitoredDomain](ctx, *j.MonitoredDomainID)
		if err != nil {
			return err
		}
		return actions.CheckDomainDNSHealth(ctx, &domain)
	}

	domains, err := model.Query[models.MonitoredDomain]().Get(ctx)
	if err != nil {
		return err
	}
	for _, domain := range domains {
		id := domain.ID
		if _, err := queue.Dispatch(ctx, CheckDNSHealth{MonitoredDomainID: &id}); err != nil {
			slog.ErrorContext(ctx, "DNS health check failed.", "monitored_domain", domain.ID, "error", err)
		}
	}
	return nil
}
