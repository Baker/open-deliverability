package actions

import (
	"testing"
	"time"

	"app/models"
)

func TestListingEventOriginBackfill(t *testing.T) {
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	event := models.ListingEvent{
		Kind:       models.ListingEventListed,
		OccurredAt: now.Add(-48 * time.Hour),
		DetectedAt: now,
	}
	got := listingEventOriginFor(event, now, false)
	if got != listingOriginHistoricalBackfill {
		t.Fatalf("origin = %d, want backfill", got)
	}
	if shouldEmailListingEvent(got) {
		t.Fatal("backfill should not email")
	}
}

func TestListingEventOriginAlreadyListedAtStart(t *testing.T) {
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	event := models.ListingEvent{
		Kind:       models.ListingEventListed,
		OccurredAt: now,
		DetectedAt: now,
	}
	if origin := listingEventOriginFor(event, now, true); origin != listingOriginAlreadyListedAtStart {
		t.Fatalf("origin = %d, want already listed", origin)
	}
}
