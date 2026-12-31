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

type CheckIPReverseDNS struct {
	MonitoredIPID *int64
}

func (CheckIPReverseDNS) JobOptions() queue.Options {
	return queue.Options{Timeout: 10 * time.Minute}
}

func (j CheckIPReverseDNS) Handle(ctx context.Context) error {
	if j.MonitoredIPID != nil {
		ip, err := model.Find[models.MonitoredIP](ctx, *j.MonitoredIPID)
		if err != nil {
			return err
		}
		return actions.CheckIPReverseDNS(ctx, &ip)
	}

	ips, err := model.Query[models.MonitoredIP]().Get(ctx)
	if err != nil {
		return err
	}
	for _, ip := range ips {
		id := ip.ID
		if _, err := queue.Dispatch(ctx, CheckIPReverseDNS{MonitoredIPID: &id}); err != nil {
			slog.ErrorContext(ctx, "IP reverse DNS check failed.", "monitored_ip", ip.ID, "error", err)
		}
	}
	return nil
}
