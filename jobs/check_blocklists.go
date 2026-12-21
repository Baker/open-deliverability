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

type CheckBlocklists struct {
	MonitoredIPID     *int64
	MonitoredDomainID *int64
}

func (CheckBlocklists) JobOptions() queue.Options {
	return queue.Options{Timeout: 10 * time.Minute}
}

func (j CheckBlocklists) Handle(ctx context.Context) error {
	if j.MonitoredIPID != nil {
		ip, err := model.Find[models.MonitoredIP](ctx, *j.MonitoredIPID)
		if err != nil {
			return err
		}
		return actions.CheckIP(ctx, &ip)
	}
	if j.MonitoredDomainID != nil {
		domain, err := model.Find[models.MonitoredDomain](ctx, *j.MonitoredDomainID)
		if err != nil {
			return err
		}
		return actions.CheckDomain(ctx, &domain)
	}

	ips, err := model.Query[models.MonitoredIP]().Get(ctx)
	if err != nil {
		return err
	}
	for _, ip := range ips {
		id := ip.ID
		if _, err := queue.Dispatch(ctx, CheckBlocklists{MonitoredIPID: &id}); err != nil {
			slog.ErrorContext(ctx, "Blocklist check failed.", "monitored_ip", ip.ID, "error", err)
		}
	}

	domains, err := model.Query[models.MonitoredDomain]().Get(ctx)
	if err != nil {
		return err
	}
	for _, domain := range domains {
		id := domain.ID
		if _, err := queue.Dispatch(ctx, CheckBlocklists{MonitoredDomainID: &id}); err != nil {
			slog.ErrorContext(ctx, "Blocklist check failed.", "monitored_domain", domain.ID, "error", err)
		}
	}
	return nil
}
