package actions

import (
	"context"
	"errors"
	"time"

	"app/models"
)

func WithListingSyncFail(ctx context.Context) context.Context {
	return context.WithValue(ctx, listingSyncFailKey{}, true)
}

func WithListingAlertSendFail(ctx context.Context) context.Context {
	return context.WithValue(ctx, listingAlertSendFailKey{}, true)
}

func ListingAlertSendFailError() error {
	return errors.New("listing alert send failed (test)")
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

func ListingAlertAllRecipientsDeliveredForTest(ctx context.Context, eventIDs []int64, users []models.User) (bool, error) {
	return listingAlertAllRecipientsDelivered(ctx, eventIDs, users)
}

func ListingAlertPendingRecipientsForTest(ctx context.Context, eventIDs []int64, users []models.User) ([]models.User, error) {
	return listingAlertPendingRecipients(ctx, eventIDs, users)
}

func UpsertListingAlertDeliveryForTest(ctx context.Context, targetType string, targetID, blocklistID int64, state string, deliveredAt time.Time) error {
	key := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	return upsertListingAlertDelivery(ctx, key, state, deliveredAt)
}

func CurrentListStateForTest(ctx context.Context, targetType string, targetID, blocklistID int64) (string, error) {
	key := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	return currentListState(ctx, key)
}

func MonitorKeyForTest(targetType string, targetID int64) string {
	return monitorKey(targetType, targetID)
}

type MonitorRefForTest struct {
	TeamID  int64
	Target  string
	Display string
}

func PlanListingAlertBucketForTest(
	ctx context.Context,
	targetType string,
	targetID, blocklistID int64,
	bucket []models.ListingEvent,
	monitors map[string]MonitorRefForTest,
	now time.Time,
) (shouldSend bool, headline string, sendCount int, lastState string, err error) {
	lookup := make(monitorLookup, len(monitors))
	for key, ref := range monitors {
		lookup[key] = monitorRef{teamID: ref.TeamID, target: ref.Target, display: ref.Display}
	}
	planKey := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	plan, err := planListingAlertBucket(ctx, planKey, bucket, lookup, now)
	if err != nil {
		return false, "", 0, "", err
	}
	headline = ""
	if len(plan.changes) > 0 {
		headline = plan.changes[0].Headline
	}
	return plan.shouldSend, headline, len(plan.send), plan.lastState, nil
}
