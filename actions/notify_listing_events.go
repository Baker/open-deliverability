package actions

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

// NotifyListingEvents sends digest emails for unnotified listing events.
func NotifyListingEvents(ctx context.Context) error {
	events, err := model.Query[models.ListingEvent]().
		WhereNull("notified_at").
		With("blocklist").
		Oldest("detected_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}
	if len(events) == 0 {
		return nil
	}

	monitors, err := loadMonitorLookup(ctx, events)
	if err != nil {
		return err
	}

	byTeam := make(map[int64][]models.ListingEvent)
	var orphan []models.ListingEvent
	for _, event := range events {
		monitor, ok := monitors.lookup(event.TargetType, event.TargetID)
		if !ok {
			orphan = append(orphan, event)
			continue
		}
		byTeam[monitor.teamID] = append(byTeam[monitor.teamID], event)
	}

	now := date.Now(ctx)
	if len(orphan) > 0 {
		if err := markSuppressed(ctx, orphan, now); err != nil {
			return err
		}
	}

	teamIDs := make([]int64, 0, len(byTeam))
	for teamID := range byTeam {
		teamIDs = append(teamIDs, teamID)
	}
	teams, err := model.FindMany[models.Team](ctx, teamIDs)
	if err != nil {
		return err
	}
	teamByID := make(map[int64]models.Team, len(teams))
	for _, team := range teams {
		teamByID[team.ID] = team
	}

	for teamID, teamEvents := range byTeam {
		team := teamByID[teamID]
		if !team.ListingAlertEmails {
			if err := markSuppressed(ctx, teamEvents, now); err != nil {
				return err
			}
			continue
		}
		if err := notifyTeam(ctx, team, teamEvents, monitors, now); err != nil {
			slog.ErrorContext(ctx, "Listing alert notify failed for team.", "team_id", team.ID, "error", err)
		}
	}
	return nil
}

func notifyTeam(ctx context.Context, team models.Team, events []models.ListingEvent, monitors monitorLookup, now time.Time) error {
	scope, err := loadListingAlertScope(ctx, team)
	if err != nil {
		return err
	}
	events, scopeSkipped := partitionListingEventsByScope(scope, events)
	if len(scopeSkipped) > 0 {
		if err := markSuppressed(ctx, scopeSkipped, now); err != nil {
			return err
		}
	}

	listed, initial, delisted, send, suppress, deliveries, err := prepareTeamListingAlerts(ctx, events, monitors, now)
	if err != nil {
		return err
	}

	if len(suppress) > 0 {
		if err := markSuppressed(ctx, suppress, now); err != nil {
			return err
		}
	}
	if len(send) == 0 {
		return nil
	}

	claimed, err := claimListingEvents(ctx, eventIDs(send), now)
	if err != nil {
		return err
	}
	if len(claimed) == 0 {
		return nil
	}

	users, err := model.Query[models.User]().WhereEq("current_team_id", team.ID).Get(ctx)
	if err != nil {
		if relErr := releaseListingEventClaims(ctx, claimed); relErr != nil {
			return relErr
		}
		return err
	}

	// Teams with no members still clear the queue: there is nobody to email but stale
	// unnotified rows would otherwise retry forever.
	if len(users) == 0 {
		return nil
	}

	baseURL := strings.TrimRight(config.From(ctx).App.URL, "/")
	digest := mails.ListingAlertDigest{
		TeamName:     team.Name,
		Listed:       listed,
		Initial:      initial,
		Delisted:     delisted,
		DashboardURL: baseURL + "/dashboard",
		SettingsURL:  baseURL + "/settings",
	}
	digest.ListedCount = len(listed) + len(initial)
	digest.DelistedCount = len(delisted)

	for _, user := range users {
		if err := mail.To(user).Send(ctx, digest); err != nil {
			if relErr := releaseListingEventClaims(ctx, claimed); relErr != nil {
				return relErr
			}
			return err
		}
	}

	if err := markDigestSent(ctx, claimed, now); err != nil {
		return err
	}
	for _, plan := range deliveries {
		if plan.recordState && plan.shouldSend {
			if err := upsertListingAlertDelivery(ctx, plan.key, plan.lastState, now); err != nil {
				return err
			}
		}
	}
	return nil
}

func claimListingEvents(ctx context.Context, ids []int64, now time.Time) ([]int64, error) {
	claimed := make([]int64, 0, len(ids))
	for _, id := range ids {
		affected, err := db.Table("listing_events").
			WhereEq("id", id).
			WhereNull("notified_at").
			Update(ctx, db.Values{"notified_at": now})
		if err != nil {
			return nil, err
		}
		if affected > 0 {
			claimed = append(claimed, id)
		}
	}
	return claimed, nil
}

func releaseListingEventClaims(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := db.Table("listing_events").
		WhereIn("id", ids).
		Update(ctx, db.Values{"notified_at": nil, "digest_sent_at": nil})
	return err
}

func markSuppressed(ctx context.Context, events []models.ListingEvent, now time.Time) error {
	if len(events) == 0 {
		return nil
	}
	_, err := db.Table("listing_events").
		WhereIn("id", eventIDs(events)).
		WhereNull("notified_at").
		Update(ctx, db.Values{"notified_at": now})
	return err
}

func markDigestSent(ctx context.Context, ids []int64, now time.Time) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := db.Table("listing_events").
		WhereIn("id", ids).
		Update(ctx, db.Values{"digest_sent_at": now})
	return err
}

func filterEvents(events []models.ListingEvent, kind string) []models.ListingEvent {
	out := make([]models.ListingEvent, 0, len(events))
	for _, event := range events {
		if event.Kind == kind {
			out = append(out, event)
		}
	}
	return out
}

func eventIDs(events []models.ListingEvent) []int64 {
	ids := make([]int64, len(events))
	for i, event := range events {
		ids[i] = event.ID
	}
	return ids
}

type monitorRef struct {
	teamID  int64
	target  string
	display string
}

type monitorLookup map[string]monitorRef

func monitorKey(targetType string, targetID int64) string {
	return fmt.Sprintf("%s:%d", targetType, targetID)
}

func (lookup monitorLookup) lookup(targetType string, targetID int64) (monitorRef, bool) {
	ref, ok := lookup[monitorKey(targetType, targetID)]
	return ref, ok
}

func loadMonitorLookup(ctx context.Context, events []models.ListingEvent) (monitorLookup, error) {
	lookup := make(monitorLookup)
	ipIDs := make(map[int64]struct{})
	domainIDs := make(map[int64]struct{})
	for _, event := range events {
		switch event.TargetType {
		case models.MonitoredIP{}.MorphName():
			ipIDs[event.TargetID] = struct{}{}
		case models.MonitoredDomain{}.MorphName():
			domainIDs[event.TargetID] = struct{}{}
		}
	}

	if len(ipIDs) > 0 {
		ids := mapKeys(ipIDs)
		ips, err := model.FindMany[models.MonitoredIP](ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, ip := range ips {
			lookup[monitorKey(ip.MorphName(), ip.ID)] = monitorRef{
				teamID:  ip.TeamID,
				target:  ip.Address,
				display: ip.Label,
			}
		}
	}
	if len(domainIDs) > 0 {
		ids := mapKeys(domainIDs)
		domains, err := model.FindMany[models.MonitoredDomain](ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, domain := range domains {
			lookup[monitorKey(domain.MorphName(), domain.ID)] = monitorRef{
				teamID:  domain.TeamID,
				target:  domain.Domain,
				display: domain.Label,
			}
		}
	}
	return lookup, nil
}

func mapKeys[K comparable](set map[K]struct{}) []K {
	out := make([]K, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	return out
}