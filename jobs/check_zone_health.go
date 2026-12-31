package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

type CheckZoneHealth struct{}

func (CheckZoneHealth) JobOptions() queue.Options {
	return queue.Options{Timeout: 10 * time.Minute}
}

func (CheckZoneHealth) Handle(ctx context.Context) error {
	return actions.CheckZoneHealth(ctx)
}
