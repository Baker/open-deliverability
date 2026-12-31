package jobs

import (
	"context"

	"go.laravel.com/queue"

	"app/actions"
)

type NotifyListingEvents struct{}

func (NotifyListingEvents) JobOptions() queue.Options {
	return queue.Options{}
}

func (NotifyListingEvents) Handle(ctx context.Context) error {
	return actions.NotifyListingEvents(ctx)
}
