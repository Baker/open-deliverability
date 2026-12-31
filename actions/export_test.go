package actions

import (
	"context"
	"time"

	"app/models"
)

// Test hooks for the actions_test package (re-exports live in listing_alert_testexport.go).

func ReclaimStaleListingClaimsForTest(ctx context.Context, now time.Time) error {
	return reclaimStaleListingClaims(ctx, now)
}

func ClaimListingEventsForTest(ctx context.Context, ids []int64, now time.Time) ([]int64, error) {
	return claimListingEvents(ctx, ids, now)
}

func MarkDigestCompletedForTest(ctx context.Context, ids []int64, now time.Time) error {
	return markDigestCompleted(ctx, ids, now)
}

func MarkSuppressedForTest(ctx context.Context, events []models.ListingEvent, now time.Time) error {
	return markSuppressed(ctx, events, now)
}

func ReleaseListingEventClaimsForTest(ctx context.Context, ids []int64) error {
	return releaseListingEventClaims(ctx, ids)
}
