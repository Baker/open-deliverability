package actions

import (
	"context"
	"time"

	"app/mails"
	"app/models"
)

const listingAlertCooldown = 6 * time.Hour

type listingEventKey struct {
	targetType  string
	targetID    int64
	blocklistID int64
}

func listingEventKeyFor(event models.ListingEvent) listingEventKey {
	return listingEventKey{
		targetType:  event.TargetType,
		targetID:    event.TargetID,
		blocklistID: event.BlocklistID,
	}
}

func prepareTeamListingAlerts(ctx context.Context, events []models.ListingEvent, monitors monitorLookup, now time.Time, scopeClosingKeys map[listingEventKey]struct{}) (listed, initial, delisted, changes []mails.ListingAlertLine, send, suppress []models.ListingEvent, deliveries []bucketPlan, err error) {
	grouped := make(map[listingEventKey][]models.ListingEvent)
	for _, event := range events {
		key := listingEventKeyFor(event)
		grouped[key] = append(grouped[key], event)
	}

	for key, bucket := range grouped {
		_, scopeClosing := scopeClosingKeys[key]
		plan, err := planListingAlertBucket(ctx, key, bucket, monitors, now, scopeClosing)
		if err != nil {
			return nil, nil, nil, nil, nil, nil, nil, err
		}
		suppress = append(suppress, plan.suppress...)
		if !plan.shouldSend {
			continue
		}
		send = append(send, plan.send...)
		listed = append(listed, plan.listed...)
		initial = append(initial, plan.initial...)
		delisted = append(delisted, plan.delisted...)
		changes = append(changes, plan.changes...)
		deliveries = append(deliveries, plan)
	}
	return listed, initial, delisted, changes, send, suppress, deliveries, nil
}
