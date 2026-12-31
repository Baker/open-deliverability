package actions

import (
	"testing"

	"app/models"
)

func TestListingAlertScopeIncludes(t *testing.T) {
	all := listingAlertScope{mode: models.ListingAlertScopeAll}
	if !all.includes(models.ListingEvent{TargetType: models.MonitoredIP{}.MorphName(), TargetID: 9}) {
		t.Fatal("all mode should include any monitor")
	}

	emptySelected := listingAlertScope{mode: models.ListingAlertScopeSelected}
	if emptySelected.includes(models.ListingEvent{TargetType: models.MonitoredIP{}.MorphName(), TargetID: 1}) {
		t.Fatal("empty selected should include nothing")
	}

	ipScope := listingAlertScope{
		mode:  models.ListingAlertScopeSelected,
		ipIDs: map[int64]struct{}{2: {}},
	}
	if !ipScope.includes(models.ListingEvent{TargetType: models.MonitoredIP{}.MorphName(), TargetID: 2}) {
		t.Fatal("ip in scope")
	}
	if ipScope.includes(models.ListingEvent{TargetType: models.MonitoredDomain{}.MorphName(), TargetID: 2}) {
		t.Fatal("domain id should not match ip scope")
	}

	domainScope := listingAlertScope{
		mode:      models.ListingAlertScopeSelected,
		domainIDs: map[int64]struct{}{3: {}},
	}
	if !domainScope.includes(models.ListingEvent{TargetType: models.MonitoredDomain{}.MorphName(), TargetID: 3}) {
		t.Fatal("domain in scope")
	}

	if ipScope.includes(models.ListingEvent{TargetType: "other", TargetID: 1}) {
		t.Fatal("unknown target type")
	}

	domainOnly := listingAlertScope{
		mode:      models.ListingAlertScopeSelected,
		domainIDs: map[int64]struct{}{9: {}},
	}
	if domainOnly.includes(models.ListingEvent{TargetType: models.MonitoredIP{}.MorphName(), TargetID: 9}) {
		t.Fatal("ip id should not match domain-only scope")
	}
	if !domainOnly.includes(models.ListingEvent{TargetType: models.MonitoredDomain{}.MorphName(), TargetID: 9}) {
		t.Fatal("domain in domain-only scope")
	}
}

func TestPartitionListingEventsByScope(t *testing.T) {
	scope := listingAlertScope{
		mode:  models.ListingAlertScopeSelected,
		ipIDs: map[int64]struct{}{1: {}},
	}
	events := []models.ListingEvent{
		{ID: 10, TargetType: models.MonitoredIP{}.MorphName(), TargetID: 1},
		{ID: 11, TargetType: models.MonitoredIP{}.MorphName(), TargetID: 2},
	}
	in, out := partitionListingEventsByScope(scope, events)
	if len(in) != 1 || len(out) != 1 || in[0].ID != 10 || out[0].ID != 11 {
		t.Fatalf("partition = in:%+v out:%+v", in, out)
	}
}
