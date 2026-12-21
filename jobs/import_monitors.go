package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

type ImportMonitors struct {
	ImportID int64
}

func (ImportMonitors) JobOptions() queue.Options {
	return queue.Options{Timeout: 15 * time.Minute}
}

func (j ImportMonitors) Handle(ctx context.Context) error {
	return actions.RunMonitorImport(ctx, j.ImportID)
}
