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

	scopeRows, err := scopeTeamInt64Column(ctx, "listing_alert_scope_monitored_ips", "monitored_ip_id", team.ID)
	if err != nil {
		return listingAlertScope{}, err
	}
	for _, id := range scopeRows {
		scope.ipIDs[id] = struct{}{}
	}

	domainRows, err := scopeTeamInt64Column(ctx, "listing_alert_scope_monitored_domains", "monitored_domain_id", team.ID)
	if err != nil {
		return listingAlertScope{}, err
	}
	for _, id := range domainRows {
		scope.domainIDs[id] = struct{}{}
	}

	groupIDs, err := scopeTeamInt64Column(ctx, "listing_alert_scope_groups", "group_id", team.ID)
	if err != nil {
		return listingAlertScope{}, err
	}
	if len(groupIDs) == 0 {
		return scope, nil
	}

	ipPivot, err := scopeInt64ColumnWhereIn(ctx, "group_monitored_ip", "monitored_ip_id", "group_id", groupIDs)
	if err != nil {
		return listingAlertScope{}, err
	}
	for _, id := range ipPivot {
		scope.ipIDs[id] = struct{}{}
	}

	domainPivot, err := scopeInt64ColumnWhereIn(ctx, "group_monitored_domain", "monitored_domain_id", "group_id", groupIDs)
	if err != nil {
		return listingAlertScope{}, err
	}
	for _, id := range domainPivot {
		scope.domainIDs[id] = struct{}{}
	}

	return scope, nil
}

func scopeTeamInt64Column(ctx context.Context, table, column string, teamID int64) ([]int64, error) {
	var ids []int64
	err := db.Table(table).WhereEq("team_id", teamID).Select(column).GetInto(ctx, &ids)
	return ids, err
}

func scopeInt64ColumnWhereIn(ctx context.Context, table, column, inColumn string, inValues []int64) ([]int64, error) {
	var ids []int64
	err := db.Table(table).WhereIn(inColumn, inValues).Select(column).GetInto(ctx, &ids)
	return ids, err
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

// splitScopeSkipped separates out-of-scope events that are permanently finished
// from confirmed delists for listings the team was already told about (delivery row exists).
func splitScopeSkipped(ctx context.Context, skipped []models.ListingEvent) (suppress []models.ListingEvent, closingDelists []models.ListingEvent, err error) {
	for _, event := range skipped {
		if event.Kind != models.ListingEventDelisted {
			suppress = append(suppress, event)
			continue
		}
		key := listingEventKeyFor(event)
		_, hasDelivery, err := loadListingAlertDelivery(ctx, key)
		if err != nil {
			return nil, nil, err
		}
		if hasDelivery {
			closingDelists = append(closingDelists, event)
			continue
		}
		suppress = append(suppress, event)
	}
	return suppress, closingDelists, nil
}
