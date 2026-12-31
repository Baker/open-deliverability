package actions

import (
	"context"
	"time"

	"app/models"
)

func shouldEmailListingEvent(_ context.Context, event models.ListingEvent) (bool, error) {
	return models.ListingEvent{}.EmailableSource(event.Source), nil
}

func listedHeadlineAndDuration(event models.ListingEvent, now time.Time) (headline, duration string) {
	when := event.OccurredAt.Format(time.RFC1123)
	if event.Source == models.ListingEventSourceInitial {
		return "Already listed when monitoring started", formatListingDuration(event.OccurredAt, now, true)
	}
	headline = "First seen listed: " + when
	duration = formatListingDuration(event.OccurredAt, now, false)
	return headline, duration
}
