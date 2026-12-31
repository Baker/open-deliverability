package actions

import (
	"app/models"
	"time"
)

func shouldEmailListingEvent(event models.ListingEvent) bool {
	return event.Source != models.ListingEventSourceBackfill
}

func listedHeadlineAndDuration(event models.ListingEvent, now time.Time) (string, string) {
	if event.Source == models.ListingEventSourceInitial {
		return "Already listed when monitoring started", formatListingDuration(event.OccurredAt, now, true)
	}
	return "First seen listed", formatListingDuration(event.OccurredAt, now, false)
}
