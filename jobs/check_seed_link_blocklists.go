package jobs

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

// CheckSeedLinkBlocklists scans link hosts from seed test diagnostics against DNSBLs.
type CheckSeedLinkBlocklists struct {
	SeedTestID int64
}

func (CheckSeedLinkBlocklists) JobOptions() queue.Options {
	return queue.Options{
		Timeout: 10 * time.Minute,
		Tries:   3,
		Backoff: []time.Duration{30 * time.Second, 2 * time.Minute},
	}
}

func (j CheckSeedLinkBlocklists) Handle(ctx context.Context) error {
	test, err := model.Find[models.SeedTest](ctx, j.SeedTestID)
	if err != nil {
		return err
	}
	return actions.CheckSeedLinkBlocklists(ctx, &test)
}
