package actions

import (
	"context"
	"time"

	"app/models"
)

// Test-only exports for feature tests (compiled into the app package, not test-only files).

type MonitorRefExport struct {
	TeamID  int64
	Target  string
	Display string
}

func MonitorKeyForTest(targetType string, targetID int64) string {
	return monitorKey(targetType, targetID)
}

type BucketPlanSnapshot struct {
	ShouldSend     bool
	ListedHeadline string
	SendCount      int
	LastState      string
}

func PlanListingAlertBucketSnapshot(
	ctx context.Context,
	targetType string,
	targetID, blocklistID int64,
	bucket []models.ListingEvent,
	monitors map[string]MonitorRefExport,
	now time.Time,
) (BucketPlanSnapshot, error) {
	lookup := NewMonitorLookupForTest(monitors)
	key := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	plan, err := planListingAlertBucket(ctx, key, bucket, lookup, now)
	if err != nil {
		return BucketPlanSnapshot{}, err
	}
	snap := BucketPlanSnapshot{ShouldSend: plan.shouldSend, SendCount: len(plan.send), LastState: plan.lastState}
	if len(plan.changes) > 0 {
		snap.ListedHeadline = plan.changes[0].Headline
	} else if len(plan.listed) > 0 {
		snap.ListedHeadline = plan.listed[0].Headline
	}
	return snap, nil
}

func NewMonitorLookupForTest(refs map[string]MonitorRefExport) monitorLookup {
	out := make(monitorLookup, len(refs))
	for key, ref := range refs {
		out[key] = monitorRef{teamID: ref.TeamID, target: ref.Target, display: ref.Display}
	}
	return out
}

func CurrentListingAlertStateForTest(ctx context.Context, targetType string, targetID, blocklistID int64) (string, error) {
	key := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	return currentListState(ctx, key)
}

func UpsertListingAlertDeliveryForTest(ctx context.Context, targetType string, targetID, blocklistID int64, state string, deliveredAt time.Time) error {
	key := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	return upsertListingAlertDelivery(ctx, key, state, deliveredAt)
}
