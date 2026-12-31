package actions

import (
	"context"
	"time"

	"app/models"
)

// Test hooks for the actions_test package.

type MonitorRefExport struct {
	TeamID  int64
	Target  string
	Display string
}

func NewMonitorLookupForTest(refs map[string]MonitorRefExport) monitorLookup {
	out := make(monitorLookup, len(refs))
	for key, ref := range refs {
		out[key] = monitorRef{teamID: ref.TeamID, target: ref.Target, display: ref.Display}
	}
	return out
}

func MonitorKeyForTest(targetType string, targetID int64) string {
	return monitorKey(targetType, targetID)
}

type BucketPlanSnapshot struct {
	ShouldSend     bool
	ListedHeadline string
	SendCount      int
}

func PlanListingAlertBucketSnapshot(
	ctx context.Context,
	targetType string,
	targetID, blocklistID int64,
	bucket []models.ListingEvent,
	monitors map[string]MonitorRefExport,
	now time.Time,
) (BucketPlanSnapshot, error) {
	key := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	plan, err := planListingAlertBucket(ctx, key, bucket, NewMonitorLookupForTest(monitors), now)
	if err != nil {
		return BucketPlanSnapshot{}, err
	}
	snap := BucketPlanSnapshot{ShouldSend: plan.shouldSend, SendCount: len(plan.send)}
	if len(plan.changes) > 0 {
		snap.ListedHeadline = plan.changes[0].Headline
	} else if len(plan.listed) > 0 {
		snap.ListedHeadline = plan.listed[0].Headline
	}
	return snap, nil
}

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

func UpsertListingAlertDeliveryForTest(ctx context.Context, targetType string, targetID, blocklistID int64, state string, deliveredAt time.Time) error {
	key := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	return upsertListingAlertDelivery(ctx, key, state, deliveredAt)
}
