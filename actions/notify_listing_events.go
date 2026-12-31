package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

// NotifyListingEvents sends one digest email per team for unnotified listing events.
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
	for _, event := range events {
		monitor, ok := monitors.lookup(event.TargetType, event.TargetID)
		if !ok {
			continue
		}
		byTeam[monitor.teamID] = append(byTeam[monitor.teamID], event)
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
			continue
		}
		if err := notifyTeam(ctx, team, teamEvents, monitors); err != nil {
			return err
		}
	}
	return nil
}

func notifyTeam(ctx context.Context, team models.Team, events []models.ListingEvent, monitors monitorLookup) error {
	scope, err := loadListingAlertScope(ctx, team)
	if err != nil {
		return err
	}
	events, scopeSkipped := partitionListingEventsByScope(scope, events)

	mailable, suppressed, err := prepareTeamListingAlerts(ctx, events)
	if err != nil {
		return err
	}
	if len(mailable) == 0 && len(suppressed) == 0 && len(scopeSkipped) == 0 {
		return nil
	}

	users, err := model.Query[models.User]().WhereEq("current_team_id", team.ID).Get(ctx)
	if err != nil {
		return err
	}

	if len(mailable) > 0 && len(users) > 0 {
		listed := filterEvents(mailable, models.ListingEventListed)
		delisted := filterEvents(mailable, models.ListingEventDelisted)

		listedLines, err := listingAlertLines(ctx, listed, monitors)
		if err != nil {
			return err
		}
		delistedLines, err := listingAlertLines(ctx, delisted, monitors)
		if err != nil {
			return err
		}

		mailableDigest := mails.ListingAlertDigest{
			TeamName:      team.Name,
			Listed:        listedLines,
			Delisted:      delistedLines,
			ListedCount:   len(listedLines),
			DelistedCount: len(delistedLines),
		}

		recipients := make([]mail.Recipient, len(users))
		for i := range users {
			recipients[i] = users[i]
		}
		if err := mail.To(recipients...).Send(ctx, mailableDigest); err != nil {
			return err
		}
	}

	now := date.Now(ctx)
	notify := append(eventIDs(mailable), eventIDs(suppressed)...)
	notify = append(notify, eventIDs(scopeSkipped)...)
	if len(notify) == 0 {
		return nil
	}
	_, err = db.Table("listing_events").
		WhereIn("id", notify).
		Update(ctx, db.Values{"notified_at": now})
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
