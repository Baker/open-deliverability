package actions

import (
	"context"

	"app/models"
	"go.laravel.com/db"
)

type listingAlertScope struct {
	mode      string
	ipIDs     map[int64]struct{}
	domainIDs map[int64]struct{}
}

func (scope listingAlertScope) includes(event models.ListingEvent) bool {
	if scope.mode != models.ListingAlertScopeSelected {
		return true
	}
	if len(scope.ipIDs) == 0 && len(scope.domainIDs) == 0 {
		return false
	}
	switch event.TargetType {
	case models.MonitoredIP{}.MorphName():
		_, ok := scope.ipIDs[event.TargetID]
		return ok
	case models.MonitoredDomain{}.MorphName():
		_, ok := scope.domainIDs[event.TargetID]
		return ok
	default:
		return false
	}
}

func loadListingAlertScope(ctx context.Context, team models.Team) (listingAlertScope, error) {
	scope := listingAlertScope{mode: team.ListingAlertScope, ipIDs: map[int64]struct{}{}, domainIDs: map[int64]struct{}{}}
	if scope.mode != models.ListingAlertScopeSelected {
		return scope, nil
	}

	scopeRows, err := db.Table("listing_alert_scope_monitored_ips").
		WhereEq("team_id", team.ID).
		Pluck[int64](ctx, "monitored_ip_id")
	if err != nil {
		return listingAlertScope{}, err
	}
	for _, id := range scopeRows {
		scope.ipIDs[id] = struct{}{}
	}

	domainRows, err := db.Table("listing_alert_scope_monitored_domains").
		WhereEq("team_id", team.ID).
		Pluck[int64](ctx, "monitored_domain_id")
	if err != nil {
		return listingAlertScope{}, err
	}
	for _, id := range domainRows {
		scope.domainIDs[id] = struct{}{}
	}

	groupIDs, err := db.Table("listing_alert_scope_groups").
		WhereEq("team_id", team.ID).
		Pluck[int64](ctx, "group_id")
	if err != nil {
		return listingAlertScope{}, err
	}
	if len(groupIDs) == 0 {
		return scope, nil
	}

	ipPivot, err := db.Table("group_monitored_ip").
		WhereIn("group_id", groupIDs).
		Pluck[int64](ctx, "monitored_ip_id")
	if err != nil {
		return listingAlertScope{}, err
	}
	for _, id := range ipPivot {
		scope.ipIDs[id] = struct{}{}
	}

	domainPivot, err := db.Table("group_monitored_domain").
		WhereIn("group_id", groupIDs).
		Pluck[int64](ctx, "monitored_domain_id")
	if err != nil {
		return listingAlertScope{}, err
	}
	for _, id := range domainPivot {
		scope.domainIDs[id] = struct{}{}
	}

	return scope, nil
}

func partitionListingEventsByScope(scope listingAlertScope, events []models.ListingEvent) (inScope []models.ListingEvent, outOfScope []models.ListingEvent) {
	for _, event := range events {
		if scope.includes(event) {
			inScope = append(inScope, event)
			continue
		}
		outOfScope = append(outOfScope, event)
	}
	return inScope, outOfScope
}
