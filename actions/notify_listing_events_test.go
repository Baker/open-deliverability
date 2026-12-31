package actions

import (
	"testing"

	"app/models"
)

func TestFilterEventsAndEventIDs(t *testing.T) {
	events := []models.ListingEvent{
		{ID: 1, Kind: models.ListingEventListed},
		{ID: 2, Kind: models.ListingEventDelisted},
		{ID: 3, Kind: models.ListingEventListed},
	}
	listed := filterEvents(events, models.ListingEventListed)
	if len(listed) != 2 || listed[0].ID != 1 || listed[1].ID != 3 {
		t.Fatalf("listed=%v", listed)
	}
	if ids := eventIDs(listed); len(ids) != 2 || ids[0] != 1 || ids[1] != 3 {
		t.Fatalf("ids=%v", ids)
	}
}

func TestMonitorLookup(t *testing.T) {
	key := monitorKey("monitored_ips", 42)
	lookup := monitorLookup{
		key: {teamID: 1, target: "203.0.113.5", display: "Edge"},
	}
	ref, ok := lookup.lookup("monitored_ips", 42)
	if !ok || ref.display != "Edge" {
		t.Fatalf("ref=%+v ok=%v", ref, ok)
	}
	if _, ok := lookup.lookup("monitored_ips", 99); ok {
		t.Fatal("missing key should miss")
	}
}

func TestMapKeys(t *testing.T) {
	set := map[int64]struct{}{3: {}, 1: {}, 2: {}}
	keys := mapKeys(set)
	if len(keys) != 3 {
		t.Fatalf("len=%d", len(keys))
	}
}
