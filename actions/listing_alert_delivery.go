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

func updateListingAlertDeliveryState(ctx context.Context, key listingEventKey, state string) error {
	if state == models.ListingAlertStateUnknown {
		return nil
	}
	existing, ok, err := loadListingAlertDelivery(ctx, key)
	if err != nil || !ok {
		return err
	}
	if existing.LastState == state {
		return nil
	}
	existing.LastState = state
	return model.Save(ctx, &existing)
}

func syncListingAlertDeliveryForScopeSuppressed(ctx context.Context, events []models.ListingEvent) error {
	if len(events) == 0 {
		return nil
	}
	seen := make(map[listingEventKey]struct{})
	for _, event := range events {
		seen[listingEventKeyFor(event)] = struct{}{}
	}
	for key := range seen {
		delivery, hasDelivery, err := loadListingAlertDelivery(ctx, key)
		if err != nil {
			return err
		}
		if !hasDelivery || delivery.AnnouncedListingEventID == nil {
			continue
		}
		view, err := currentListStateView(ctx, key)
		if err != nil {
			return err
		}
		if err := updateListingAlertDeliveryState(ctx, key, view.state); err != nil {
			return err
		}
	}
	return nil
}

func upsertListingAlertDelivery(ctx context.Context, key listingEventKey, state string, deliveredAt time.Time, announcedListingEventID *int64) error {
	if state == models.ListingAlertStateUnknown {
		return nil
	}
	if state == models.ListingAlertStateClear {
		announcedListingEventID = nil
	}
	existing, ok, err := loadListingAlertDelivery(ctx, key)
	if err != nil {
		return err
	}
	if ok {
		existing.LastState = state
		existing.DeliveredAt = deliveredAt
		if announcedListingEventID != nil {
			existing.AnnouncedListingEventID = announcedListingEventID
		}
		if state == models.ListingAlertStateClear {
			existing.AnnouncedListingEventID = nil
		}
		return model.Save(ctx, &existing)
	}
	return model.Create(ctx, &models.ListingAlertDelivery{
		TargetType:              key.targetType,
		TargetID:                key.targetID,
		BlocklistID:             key.blocklistID,
		LastState:               state,
		DeliveredAt:             deliveredAt,
		AnnouncedListingEventID: announcedListingEventID,
	})
}

type listStateView struct {
	state             string
	latestCheckFailed bool
}

func currentListState(ctx context.Context, key listingEventKey) (string, error) {
	view, err := currentListStateView(ctx, key)
	if err != nil {
		return "", err
	}
	return view.state, nil
}

func currentListStateView(ctx context.Context, key listingEventKey) (listStateView, error) {
	latest, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", key.targetType).
		WhereEq("target_id", key.targetID).
		WhereEq("blocklist_id", key.blocklistID).
		Latest("checked_at").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			state, err := listingOpenListState(ctx, key)
			return listStateView{state: state}, err
		}
		return listStateView{}, err
	}
	check := latest
	latestFailed := check.Status == "error"
	if latestFailed {
		check, err = model.Query[models.BlocklistCheck]().
			WhereEq("target_type", key.targetType).
			WhereEq("target_id", key.targetID).
			WhereEq("blocklist_id", key.blocklistID).
			Where("status", "!=", "error").
			WhereLt("checked_at", latest.CheckedAt).
			Latest("checked_at").
			First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				state, err := listingOpenListState(ctx, key)
				return listStateView{state: state, latestCheckFailed: true}, err
			}
			return listStateView{}, err
		}
	}
	state := blocklistCheckListState(check.Status)
	if state == models.ListingAlertStateClear {
		open, err := openListingSpan(ctx, key)
		if err != nil {
			return listStateView{}, err
		}
		if open {
			state = models.ListingAlertStateListed
		}
	}
	return listStateView{state: state, latestCheckFailed: latestFailed}, nil
}

func openListingSpan(ctx context.Context, key listingEventKey) (bool, error) {
	checks, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", key.targetType).
		WhereEq("target_id", key.targetID).
		WhereEq("blocklist_id", key.blocklistID).
		With("blocklist").
		Oldest("checked_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return false, err
	}
	open, _ := listingSpans(checks)
	_, ok := open[key.blocklistID]
	return ok, nil
}

func listingOpenListState(ctx context.Context, key listingEventKey) (string, error) {
	open, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", key.targetType).
		WhereEq("target_id", key.targetID).
		WhereEq("blocklist_id", key.blocklistID).
		WhereEq("status", "listed").
		Latest("checked_at").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return models.ListingAlertStateUnknown, nil
		}
		return "", err
	}
	if open.Status == "listed" {
		return models.ListingAlertStateListed, nil
	}
	return models.ListingAlertStateUnknown, nil
}

func blocklistCheckListState(status string) string {
	switch status {
	case "listed":
		return models.ListingAlertStateListed
	case "clean":
		return models.ListingAlertStateClear
	default:
		return models.ListingAlertStateUnknown
	}
}

type bucketPlan struct {
	key         listingEventKey
	send        []models.ListingEvent
	suppress    []models.ListingEvent
	listed      []mails.ListingAlertLine
	initial     []mails.ListingAlertLine
	delisted    []mails.ListingAlertLine
	changes     []mails.ListingAlertLine
	listedN     int
	delistedN   int
	lastState   string
	shouldSend  bool
	recordState bool
}

func planListingAlertBucket(ctx context.Context, key listingEventKey, bucket []models.ListingEvent, monitors monitorLookup, now time.Time, scopeClosingDelist bool) (bucketPlan, error) {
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

	listedN, delistedN := countListedDelisted(bucket)

	delivery, hasDelivery, err := loadListingAlertDelivery(ctx, key)
	if err != nil {
		return plan, err
	}
	episodeAnnounced, err := listingEpisodeAnnounced(ctx, key)
	if err != nil {
		return plan, err
	}
	stateView, err := currentListStateView(ctx, key)
	if err != nil {
		return plan, err
	}
	if hasDelivery && !delivery.DeliveredAt.IsZero() && now.Sub(delivery.DeliveredAt) < listingAlertCooldown {
		closingAnnouncedListing := scopeClosingDelist && delistedN > 0 && listedN == 0 && stateView.state == models.ListingAlertStateClear && episodeAnnounced
		if !closingAnnouncedListing {
			return plan, nil
		}
	}
	state := stateView.state
	plan.lastState = state
	plan.recordState = state != models.ListingAlertStateUnknown
	plan.listedN = listedN
	plan.delistedN = delistedN

	if hasDelivery && delivery.LastState == state {
		onlyInitial := len(emailable) == 1 && emailable[0].Source == models.ListingEventSourceInitial
		if !onlyInitial {
			plan.suppress = append(plan.suppress, emailable...)
			return plan, nil
		}
	}

	if !episodeAnnounced && delistedN > 0 && listedN == 0 {
		plan.suppress = append(plan.suppress, emailable...)
		return plan, nil
	}

	usePostCooldownSummary := hasDelivery

	if !usePostCooldownSummary {
		for _, event := range emailable {
			line, section, err := listingAlertLineForEvent(ctx, event, monitors, now)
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
	monitor, _ := monitors.lookup(key.targetType, key.targetID)
	if len(emailable) == 1 {
		line, _, err := listingAlertLineForEvent(ctx, emailable[0], monitors, now)
		if err != nil {
			return plan, err
		}
		if stateView.latestCheckFailed {
			line.Headline = appendLatestCheckFailedSuffix(line.Headline)
		}
		plan.changes = append(plan.changes, line)
	} else {
		plan.changes = append(plan.changes, mails.ListingAlertLine{
			Grouped:      true,
			CurrentState: state,
			MonitorLabel: displayLabel(monitor),
			Address:      monitor.target,
			Blocklist:    blocklistName,
			Headline:     groupedBucketSummary(listedN, delistedN, state, blocklistName, stateView.latestCheckFailed),
			MonitorURL:   monitorShowURL(ctx, key.targetType, key.targetID),
		})
	}
	plan.send = emailable
	plan.shouldSend = true
	return plan, nil
}

func eventEmailableSource(source string) bool {
	return models.ListingEvent{}.EmailableSource(source)
}

func countListedDelisted(events []models.ListingEvent) (listedN, delistedN int) {
	for _, event := range events {
		if !eventEmailableSource(event.Source) {
			continue
		}
		switch event.Kind {
		case models.ListingEventListed:
			listedN++
		case models.ListingEventDelisted:
			delistedN++
		}
	}
	return listedN, delistedN
}

func groupedBucketSummary(listedN, delistedN int, state, blocklistName string, latestCheckFailed bool) string {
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
	currently := currentStatePhrase(state, blocklistName, latestCheckFailed)
	if activity.Len() == 0 {
		return currently
	}
	return fmt.Sprintf("%s; %s", activity.String(), currently)
}

func appendLatestCheckFailedSuffix(headline string) string {
	if strings.Contains(headline, "; latest check failed") {
		return headline
	}
	if headline == "" {
		return "; latest check failed"
	}
	return headline + "; latest check failed"
}

func currentStatePhrase(state, blocklistName string, latestCheckFailed bool) string {
	var phrase string
	switch state {
	case models.ListingAlertStateListed:
		if blocklistName != "" {
			phrase = "currently listed on " + blocklistName
		} else {
			phrase = "currently listed"
		}
	case models.ListingAlertStateClear:
		if blocklistName != "" {
			phrase = "currently clear on " + blocklistName
		} else {
			phrase = "currently clear"
		}
	default:
		phrase = "status unknown"
	}
	if latestCheckFailed {
		return phrase + "; latest check failed"
	}
	return phrase
}
