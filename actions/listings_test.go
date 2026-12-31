package actions

import (
	"testing"
	"time"

	"app/dnsbl"
	"app/models"
)

func TestListingsSortsByStartedAtThenName(t *testing.T) {
	t0 := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	t1 := t0.Add(time.Hour)
	checks := []models.BlocklistCheck{
		{BlocklistID: 1, Status: dnsbl.Listed, CheckedAt: t0, Blocklist: &models.Blocklist{ID: 1, Name: "Bravo"}},
		{BlocklistID: 2, Status: dnsbl.Listed, CheckedAt: t0, Blocklist: &models.Blocklist{ID: 2, Name: "Alpha"}},
		{BlocklistID: 3, Status: dnsbl.Listed, CheckedAt: t1, Blocklist: &models.Blocklist{ID: 3, Name: "Charlie"}},
	}
	got := Listings(checks)
	if len(got) < 3 {
		t.Fatalf("listings = %#v", got)
	}
	if !got[0].StartedAt.Equal(t1) {
		t.Fatalf("newest first: %#v", got[0])
	}
	if !got[1].StartedAt.Equal(got[2].StartedAt) || got[1].Name != "Alpha" || got[2].Name != "Bravo" {
		t.Fatalf("tie-break names: %#v %#v", got[1], got[2])
	}
}
