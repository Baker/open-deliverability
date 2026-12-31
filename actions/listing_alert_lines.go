package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/dnsbl/resolvers"
	"app/mails"
	"app/models"
)

func listingAlertLines(ctx context.Context, events []models.ListingEvent, monitors monitorLookup, track listingAlertTrack) ([]mails.ListingAlertLine, error) {
	lines := make([]mails.ListingAlertLine, 0, len(events))
	for _, event := range events {
		monitor, ok := monitors.lookup(event.TargetType, event.TargetID)
		if !ok {
			continue
		}
		blocklist := ""
		zone := ""
		var delistTemplate *string
		if event.Blocklist != nil {
			blocklist = event.Blocklist.Name
			zone = event.Blocklist.Zone
			delistTemplate = event.Blocklist.DelistURL
		}
		line := mails.ListingAlertLine{
			MonitorLabel: displayLabel(monitor),
			Address:      monitor.target,
			Blocklist:    blocklist,
		}
		switch event.Kind {
		case models.ListingEventListed:
			check, err := checkAtListing(ctx, event)
			if err != nil {
				return nil, err
			}
			line.ReturnCode = returnCodeText(check.ReturnCode)
			line.Note = checkNote(zone, line.ReturnCode)
			if delistTemplate != nil && strings.TrimSpace(*delistTemplate) != "" {
				line.DelistURL = DelistHref(*delistTemplate, monitor.target)
			}
			first, firstListed, _ := track.firstCheck(listingEventKeyFor(event))
			origin := listingEventOriginFor(event, first, firstListed)
			line.Headline, line.Duration = listedHeadlineAndDuration(origin, event.OccurredAt, event.DetectedAt)
		case models.ListingEventDelisted:
			firstClear, confirmed, err := delistChecks(ctx, event)
			if err != nil {
				return nil, err
			}
			if listedCheck, err := checkAtListing(ctx, event); err != nil {
				return nil, err
			} else {
				line.ReturnCode = returnCodeText(listedCheck.ReturnCode)
				line.Note = checkNote(zone, line.ReturnCode)
			}
			line.Headline = "First seen clear"
			line.FirstSeenClearAt = firstClear.CheckedAt
			line.ConfirmedAt = confirmed.CheckedAt
			if listedStart, atLeast, err := pairedListedStart(ctx, track, event); err != nil {
				return nil, err
			} else if !listedStart.IsZero() {
				line.Duration = formatListingDuration(listedStart, firstClear.CheckedAt, atLeast)
			}
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func displayLabel(monitor monitorRef) string {
	if monitor.display == "" {
		return monitor.target
	}
	return monitor.display
}

func listedHeadlineAndDuration(origin listingEventOrigin, started, now time.Time) (string, string) {
	switch origin {
	case listingOriginAlreadyListedAtStart:
		return "Already listed when monitoring started", formatListingDuration(started, now, true)
	default:
		return "First seen listed", formatListingDuration(started, now, false)
	}
}

func formatListingDuration(from, until time.Time, atLeast bool) string {
	if from.IsZero() || until.Before(from) {
		return ""
	}
	prefix := ""
	if atLeast {
		prefix = "Listed for at least "
	} else {
		prefix = "Listed for "
	}
	return prefix + humanDuration(until.Sub(from))
}

func humanDuration(d time.Duration) string {
	if d < time.Minute {
		return "under a minute"
	}
	hours := int(d.Hours())
	if hours < 24 {
		if hours < 1 {
			return fmt.Sprintf("%d minutes", int(d.Minutes()))
		}
		return fmt.Sprintf("%d hours", hours)
	}
	days := hours / 24
	if days == 1 {
		return "1 day"
	}
	return fmt.Sprintf("%d days", days)
}

func checkAtListing(ctx context.Context, event models.ListingEvent) (models.BlocklistCheck, error) {
	check, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", event.TargetType).
		WhereEq("target_id", event.TargetID).
		WhereEq("blocklist_id", event.BlocklistID).
		WhereEq("status", "listed").
		Where("checked_at", "<=", event.OccurredAt).
		Latest("checked_at").
		First(ctx)
	if err != nil && db.IsNotFound(err) {
		return models.BlocklistCheck{CheckedAt: event.OccurredAt}, nil
	}
	return check, err
}

func delistChecks(ctx context.Context, event models.ListingEvent) (firstClear, confirmed models.BlocklistCheck, err error) {
	firstClear, err = model.Query[models.BlocklistCheck]().
		WhereEq("target_type", event.TargetType).
		WhereEq("target_id", event.TargetID).
		WhereEq("blocklist_id", event.BlocklistID).
		WhereEq("status", "clean").
		WhereEq("checked_at", event.OccurredAt).
		First(ctx)
	if err != nil {
		return models.BlocklistCheck{}, models.BlocklistCheck{}, err
	}
	confirmed, err = model.Query[models.BlocklistCheck]().
		WhereEq("target_type", event.TargetType).
		WhereEq("target_id", event.TargetID).
		WhereEq("blocklist_id", event.BlocklistID).
		WhereEq("status", "clean").
		Where("checked_at", ">", event.OccurredAt).
		Oldest("checked_at").
		OrderBy("id").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return firstClear, firstClear, nil
		}
		return models.BlocklistCheck{}, models.BlocklistCheck{}, err
	}
	return firstClear, confirmed, nil
}

func pairedListedStart(ctx context.Context, track listingAlertTrack, delist models.ListingEvent) (time.Time, bool, error) {
	listed, err := model.Query[models.ListingEvent]().
		WhereEq("target_type", delist.TargetType).
		WhereEq("target_id", delist.TargetID).
		WhereEq("blocklist_id", delist.BlocklistID).
		WhereEq("kind", models.ListingEventListed).
		Where("occurred_at", "<=", delist.OccurredAt).
		Latest("occurred_at").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return time.Time{}, false, nil
		}
		return time.Time{}, false, err
	}
	first, listedOnFirst, _ := track.firstCheck(listingEventKeyFor(delist))
	atLeast := listingEventOriginFor(listed, first, listedOnFirst) == listingOriginAlreadyListedAtStart
	return listed.OccurredAt, atLeast, nil
}

func returnCodeText(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func checkNote(zone, code string) string {
	if zone == "" || code == "" {
		return ""
	}
	return resolvers.Note(zone, code)
}
