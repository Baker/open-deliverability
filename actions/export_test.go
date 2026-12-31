package actions

import (
	"context"
	"time"

	"app/mails"
	"app/models"
)

type sendListingAlertDigestFunc func(ctx context.Context, user models.User, digest mails.ListingAlertDigest) error

func ContextWithSyncListingEventsForTest(ctx context.Context, fn syncListingEventsFunc) context.Context {
	if fn == nil {
		return ctx
	}
	return context.WithValue(ctx, syncListingEventsCtxKey{}, fn)
}

func InvokeSyncListingEventsForTest(ctx context.Context, targetType string, targetID int64, newChecks map[int64]int64) error {
	return defaultSyncListingEvents(ctx, targetType, targetID, newChecks)
}

func NoteListingSyncFailedForTest(ctx context.Context, targetType string, targetID, blocklistID, newCheckID int64) error {
	return noteListingSyncFailed(ctx, targetType, targetID, blocklistID, newCheckID)
}

func SetSendListingAlertDigestForTest(fn sendListingAlertDigestFunc) func() {
	prev := sendListingAlertDigest
	if fn == nil {
		sendListingAlertDigest = defaultSendListingAlertDigest
	} else {
		sendListingAlertDigest = fn
	}
	return func() { sendListingAlertDigest = prev }
}

func InvokeSendListingAlertDigestForTest(ctx context.Context, user models.User, digest mails.ListingAlertDigest) error {
	return defaultSendListingAlertDigest(ctx, user, digest)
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

func SplitScopeSkippedForTest(ctx context.Context, skipped []models.ListingEvent) (suppress []models.ListingEvent, closingDelists []models.ListingEvent, err error) {
	return splitScopeSkipped(ctx, skipped)
}

func ListingScopeIncludesForTest(ctx context.Context, team models.Team, event models.ListingEvent) (bool, error) {
	scope, err := loadListingAlertScope(ctx, team)
	if err != nil {
		return false, err
	}
	return scope.includes(event), nil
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

func ListingAlertRecipientDeliveryCompleteForTest(ctx context.Context, eventID, userID int64) (bool, error) {
	return listingAlertRecipientDeliveryComplete(ctx, eventID, userID)
}

func NoteListingAlertRecipientDeliveryFailureForTest(ctx context.Context, eventIDs []int64, userID int64, cause error) error {
	return noteListingAlertRecipientDeliveryFailure(ctx, eventIDs, userID, cause)
}

func RecordListingAlertRecipientDeliveriesForTest(ctx context.Context, eventIDs []int64, userID int64, sentAt time.Time) error {
	return recordListingAlertRecipientDeliveries(ctx, eventIDs, userID, sentAt)
}

func ListingAlertMaxRecipientDeliveryAttemptsForTest() int {
	return listingAlertMaxRecipientDeliveryAttempts
}

func ListingAlertPendingEventIDsForUserForTest(ctx context.Context, userID int64, eventIDs []int64) ([]int64, error) {
	return listingAlertPendingEventIDsForUser(ctx, userID, eventIDs)
}

func UpsertListingAlertDeliveryForTest(ctx context.Context, targetType string, targetID, blocklistID int64, state string, deliveredAt time.Time, announcedListingEventID *int64) error {
	key := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	return upsertListingAlertDelivery(ctx, key, state, deliveredAt, announcedListingEventID)
}

func CurrentListStateForTest(ctx context.Context, targetType string, targetID, blocklistID int64) (string, error) {
	key := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	return currentListState(ctx, key)
}

func MonitorKeyForTest(targetType string, targetID int64) string {
	return monitorKey(targetType, targetID)
}

func HasListingSyncPendingForTest(ctx context.Context, targetType string, targetID, blocklistID, newCheckID int64) (bool, error) {
	return hasListingSyncPending(ctx, targetType, targetID, blocklistID, newCheckID)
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
	plan, err := planListingAlertBucket(ctx, planKey, bucket, lookup, now, false)
	if err != nil {
		return false, "", 0, "", err
	}
	headline = ""
	if len(plan.changes) > 0 {
		headline = plan.changes[0].Headline
	}
	return plan.shouldSend, headline, len(plan.send), plan.lastState, nil
}

func SyncListingAlertDeliveryForScopeSuppressedForTest(ctx context.Context, events []models.ListingEvent) error {
	return syncListingAlertDeliveryForScopeSuppressed(ctx, events)
}

func UpdateListingAlertDeliveryStateForTest(ctx context.Context, targetType string, targetID, blocklistID int64, state string) error {
	key := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	return updateListingAlertDeliveryState(ctx, key, state)
}

func ListingEpisodeAnnouncedForTest(ctx context.Context, targetType string, targetID, blocklistID int64) (bool, error) {
	key := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	return listingEpisodeAnnounced(ctx, key)
}

func UpsertListingAlertDeliveryPartialForTest(ctx context.Context, targetType string, targetID, blocklistID int64, state string, announcedListingEventID *int64) error {
	key := listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID}
	return upsertListingAlertDeliveryPartial(ctx, key, state, announcedListingEventID)
}

func SyncListingAlertDeliveryAfterRecipientSendForTest(ctx context.Context, now time.Time, recordClearState bool) error {
	return syncListingAlertDeliveryAfterRecipientSend(ctx, nil, now, recordClearState)
}

func SyncListingAlertDeliveryAfterRecipientSendPlanForTest(
	ctx context.Context,
	targetType string,
	targetID, blocklistID, listingEventID int64,
	state string,
	now time.Time,
	recordClearState bool,
) error {
	id := listingEventID
	plan := bucketPlan{
		key:         listingEventKey{targetType: targetType, targetID: targetID, blocklistID: blocklistID},
		shouldSend:  true,
		recordState: true,
		lastState:   state,
		send: []models.ListingEvent{{
			ID: id, TargetType: targetType, TargetID: targetID, BlocklistID: blocklistID,
			Kind: models.ListingEventListed, Source: models.ListingEventSourceLive,
		}},
	}
	return syncListingAlertDeliveryAfterRecipientSend(ctx, []bucketPlan{plan}, now, recordClearState)
}
