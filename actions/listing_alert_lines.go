package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/dnsbl/resolvers"
	"app/mails"
	"app/models"
)

func listingAlertLineForEvent(ctx context.Context, event models.ListingEvent, monitors monitorLookup, asOf time.Time) (mails.ListingAlertLine, string, error) {
	monitor, ok := monitors.lookup(event.TargetType, event.TargetID)
	if !ok {
		return mails.ListingAlertLine{}, "", nil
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
		MonitorURL:   monitorShowURL(ctx, event.TargetType, event.TargetID),
	}
	switch event.Kind {
	case models.ListingEventListed:
		check, err := checkAtListing(ctx, event)
		if err != nil {
			return line, "", err
		}
		line.ReturnCode = returnCodeText(check.ReturnCode)
		line.Note = listingAlertNote(zone, check, line.ReturnCode)
		if delistTemplate != nil && strings.TrimSpace(*delistTemplate) != "" {
			line.DelistURL = DelistHref(*delistTemplate, monitor.target)
		}
		line.Headline, line.Duration = listedHeadlineAndDuration(ctx, event, asOf)
		if event.Source == models.ListingEventSourceInitial || isRecoveredInitialListing(ctx, event) {
			return line, "initial", nil
		}
		return line, "listed", nil
	case models.ListingEventDelisted:
		if listedCheck, err := checkAtListing(ctx, event); err != nil {
			return line, "", err
		} else {
			line.ReturnCode = returnCodeText(listedCheck.ReturnCode)
			line.Note = listingAlertNote(zone, listedCheck, line.ReturnCode)
		}
		line.FirstSeenClear = event.OccurredAt.Format(time.RFC1123)
		if listedStart, atLeast, err := pairedListedStart(ctx, event); err != nil {
			return line, "", err
		} else if !listedStart.IsZero() {
			line.Duration = formatListingDuration(listedStart, event.OccurredAt, atLeast)
		}
		line.Headline = "Confirmed delist"
		if confirmed, err := confirmedCleanCheck(ctx, event); err != nil {
			return line, "", err
		} else if !confirmed.CheckedAt.IsZero() {
			line.ConfirmedAt = confirmed.CheckedAt
		}
		return line, "delisted", nil
	}
	return line, "listed", nil
}

func monitorShowURL(ctx context.Context, targetType string, targetID int64) string {
	base := strings.TrimRight(config.From(ctx).App.URL, "/")
	domainType := models.MonitoredDomain{}.MorphName()
	if targetType == domainType {
		return fmt.Sprintf("%s/monitored-domains/%d", base, targetID)
	}
	return fmt.Sprintf("%s/monitored-ips/%d", base, targetID)
}

func pluralUnit(n int, singular, plural string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", singular)
	}
	return fmt.Sprintf("%d %s", n, plural)
}

func displayLabel(monitor monitorRef) string {
	if monitor.display == "" {
		return monitor.target
	}
	return monitor.display
}

func formatListingDuration(from, until time.Time, atLeast bool) string {
	if from.IsZero() || until.Before(from) {
		return ""
	}
	d := until.Sub(from)
	human := humanDuration(d)
	if human == "under a minute" {
		atLeast = false
	}
	prefix := "Listed for "
	if atLeast {
		prefix = "Listed for at least "
	}
	return prefix + human
}

func humanDuration(d time.Duration) string {
	if d < time.Minute {
		return "under a minute"
	}
	hours := int(d.Hours())
	if hours < 24 {
		if hours < 1 {
			return pluralUnit(int(d.Minutes()), "minute", "minutes")
		}
		return pluralUnit(hours, "hour", "hours")
	}
	days := hours / 24
	return pluralUnit(days, "day", "days")
}

func checkAtListing(ctx context.Context, event models.ListingEvent) (models.BlocklistCheck, error) {
	check, err := model.Query[models.BlocklistCheck]().
		With("blocklist").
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

func confirmedCleanCheck(ctx context.Context, event models.ListingEvent) (models.BlocklistCheck, error) {
	check, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", event.TargetType).
		WhereEq("target_id", event.TargetID).
		WhereEq("blocklist_id", event.BlocklistID).
		WhereEq("status", "clean").
		Where("checked_at", ">", event.OccurredAt).
		Oldest("checked_at").
		OrderBy("id").
		First(ctx)
	if err != nil && db.IsNotFound(err) {
		return models.BlocklistCheck{}, nil
	}
	return check, err
}

func pairedListedStart(ctx context.Context, delist models.ListingEvent) (time.Time, bool, error) {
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
	atLeast := listed.Source == models.ListingEventSourceInitial
	if !atLeast && listed.Source == models.ListingEventSourceRecovered {
		atLeast = isRecoveredInitialListing(ctx, listed)
	}
	return listed.OccurredAt, atLeast, nil
}

func returnCodeText(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func listingAlertNote(zone string, check models.BlocklistCheck, code string) string {
	if strings.TrimSpace(check.Note) != "" {
		return strings.TrimSpace(check.Note)
	}
	if zone == "" && check.Blocklist != nil {
		zone = check.Blocklist.Zone
	}
	if zone == "" || code == "" {
		return ""
	}
	return resolvers.Note(zone, code)
}
