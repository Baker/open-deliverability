package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

func loadListingAlertDelivery(ctx context.Context, key listingEventKey) (models.ListingAlertDelivery, bool, error) {
	row, err := model.Query[models.ListingAlertDelivery]().
		WhereEq("target_type", key.targetType).
		WhereEq("target_id", key.targetID).
		WhereEq("blocklist_id", key.blocklistID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return models.ListingAlertDelivery{}, false, nil
		}
		return models.ListingAlertDelivery{}, false, err
	}
	return row, true, nil
}

func upsertListingAlertDelivery(ctx context.Context, key listingEventKey, state string, deliveredAt time.Time) error {
	existing, ok, err := loadListingAlertDelivery(ctx, key)
	if err != nil {
		return err
	}
	if ok {
		existing.LastState = state
		existing.DeliveredAt = deliveredAt
		return model.Save(ctx, &existing)
	}
	return model.Create(ctx, &models.ListingAlertDelivery{
		TargetType:  key.targetType,
		TargetID:    key.targetID,
		BlocklistID: key.blocklistID,
		LastState:   state,
		DeliveredAt: deliveredAt,
	})
}

func currentListState(ctx context.Context, key listingEventKey) (string, error) {
	check, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", key.targetType).
		WhereEq("target_id", key.targetID).
		WhereEq("blocklist_id", key.blocklistID).
		Latest("checked_at").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return models.ListingAlertStateClear, nil
		}
		return "", err
	}
	if check.Status == "listed" {
		return models.ListingAlertStateListed, nil
	}
	return models.ListingAlertStateClear, nil
}

type bucketPlan struct {
	key          listingEventKey
	send         []models.ListingEvent
	suppress     []models.ListingEvent
	listed       []mails.ListingAlertLine
	initial      []mails.ListingAlertLine
	delisted     []mails.ListingAlertLine
	lastState    string
	shouldSend   bool
	recordState  bool
}

func planListingAlertBucket(ctx context.Context, key listingEventKey, bucket []models.ListingEvent, monitors monitorLookup, now time.Time) (bucketPlan, error) {
	plan := bucketPlan{key: key}
	emailable := make([]models.ListingEvent, 0, len(bucket))
	for _, event := range bucket {
		ok, err := shouldEmailListingEvent(ctx, event)
		if err != nil {
			return plan, err
		}
		if !ok {
			plan.suppress = append(plan.suppress, event)
			continue
		}
		emailable = append(emailable, event)
	}
	if len(emailable) == 0 {
		return plan, nil
	}

	delivery, hasDelivery, err := loadListingAlertDelivery(ctx, key)
	if err != nil {
		return plan, err
	}
	if hasDelivery && now.Sub(delivery.DeliveredAt) < listingAlertCooldown {
		plan.suppress = append(plan.suppress, emailable...)
		return plan, nil
	}

	state, err := currentListState(ctx, key)
	if err != nil {
		return plan, err
	}
	plan.lastState = state
	plan.recordState = true

	if hasDelivery && delivery.LastState == state {
		onlyInitial := len(emailable) == 1 && emailable[0].Source == models.ListingEventSourceInitial
		if !onlyInitial {
			plan.suppress = append(plan.suppress, emailable...)
			return plan, nil
		}
	}

	useGrouped := hasDelivery && len(emailable) > 1

	if !useGrouped {
		for _, event := range emailable {
			line, section, err := listingAlertLineForEvent(ctx, event, monitors)
			if err != nil {
				return plan, err
			}
			switch section {
			case "initial":
				plan.initial = append(plan.initial, line)
			case "delisted":
				plan.delisted = append(plan.delisted, line)
			default:
				plan.listed = append(plan.listed, line)
			}
		}
		plan.send = emailable
		plan.shouldSend = true
		return plan, nil
	}

	blocklistName := ""
	if emailable[0].Blocklist != nil {
		blocklistName = emailable[0].Blocklist.Name
	}
	listedN, delistedN := 0, 0
	for _, event := range emailable {
		switch event.Kind {
		case models.ListingEventListed:
			listedN++
		case models.ListingEventDelisted:
			delistedN++
		}
	}
	monitor, _ := monitors.lookup(key.targetType, key.targetID)
	plan.listed = append(plan.listed, mails.ListingAlertLine{
		MonitorLabel: displayLabel(monitor),
		Address:      monitor.target,
		Blocklist:    blocklistName,
		Headline:     groupedBucketSummary(listedN, delistedN, state, blocklistName),
		MonitorURL:   monitorShowURL(ctx, key.targetType, key.targetID),
	})
	plan.send = emailable
	plan.shouldSend = true
	return plan, nil
}

func groupedBucketSummary(listedN, delistedN int, state, blocklistName string) string {
	var activity strings.Builder
	if listedN > 0 {
		activity.WriteString("listed ")
		activity.WriteString(pluralUnit(listedN, "time", "times"))
	}
	if delistedN > 0 {
		if activity.Len() > 0 {
			activity.WriteString(" and delisted ")
		} else {
			activity.WriteString("delisted ")
		}
		activity.WriteString(pluralUnit(delistedN, "time", "times"))
	}
	currently := "currently clear"
	if state == models.ListingAlertStateListed {
		currently = "currently listed on " + blocklistName
	} else if blocklistName != "" {
		currently = "currently clear on " + blocklistName
	}
	if activity.Len() == 0 {
		return currently
	}
	return fmt.Sprintf("%s; %s", activity.String(), currently)
}