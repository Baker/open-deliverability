package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type PollSeedPlacement struct {
	Placement models.SeedPlacement `queue:"model"`
}

func (PollSeedPlacement) JobOptions() queue.Options {
	return queue.Options{
		RetryFor: 45 * time.Minute,
		Timeout:  2 * time.Minute,
	}
}

func (j PollSeedPlacement) Handle(ctx context.Context) error {
	outcome, err := actions.PollPlacement(ctx, &j.Placement)
	if err != nil {
		return err
	}
	if outcome == actions.PollLater {
		return queue.Release(time.Minute)
	}
	return nil
}
