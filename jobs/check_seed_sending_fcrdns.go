package jobs

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

// CheckSeedSendingFCrDNS resolves forward-confirmed reverse DNS for a seed test sending IP.
type CheckSeedSendingFCrDNS struct {
	SeedTestID int64
}

func (CheckSeedSendingFCrDNS) JobOptions() queue.Options {
	return queue.Options{Timeout: 2 * time.Minute}
}

func (j CheckSeedSendingFCrDNS) Handle(ctx context.Context) error {
	test, err := model.Find[models.SeedTest](ctx, j.SeedTestID)
	if err != nil {
		return err
	}
	return actions.CheckSeedSendingFCrDNS(ctx, &test)
}
