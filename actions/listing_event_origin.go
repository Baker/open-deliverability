package actions

import (
	"time"

	"app/models"
)

// listingEventOrigin classifies why a listing_events row exists. The values are
// derived from timestamps and check history until listing_events carries an
// explicit origin column in M1.
type listingEventOrigin int

const (
	listingOriginLiveListed listingEventOrigin = iota
	listingOriginAlreadyListedAtStart
	listingOriginHistoricalBackfill
)

// Backfill lag is how far occurred_at may sit behind detected_at before we treat
// the row as historical replay rather than a live detection.
const listingBackfillLag = 2 * sweepGap

func listingEventOriginFor(event models.ListingEvent, firstCheckAt time.Time, firstCheckListed bool) listingEventOrigin {
	if event.Kind != models.ListingEventListed {
		return listingOriginLiveListed
	}
	if event.DetectedAt.Sub(event.OccurredAt) > listingBackfillLag {
		return listingOriginHistoricalBackfill
	}
	if firstCheckListed && event.OccurredAt.Equal(firstCheckAt) {
		return listingOriginAlreadyListedAtStart
	}
	return listingOriginLiveListed
}

func shouldEmailListingEvent(origin listingEventOrigin) bool {
	return origin != listingOriginHistoricalBackfill
}
