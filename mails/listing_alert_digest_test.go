package mails

import "testing"

func TestListingAlertDigestSubjectsAndSuffix(t *testing.T) {
	if got := pluralSuffix(1); got != "" {
		t.Fatalf("singular suffix %q", got)
	}
	if got := pluralSuffix(3); got != "s" {
		t.Fatalf("plural suffix %q", got)
	}

	digest := ListingAlertDigest{
		TeamName:      "Acme",
		ListedCount:   2,
		DelistedCount: 1,
		Listed: []ListingAlertLine{
			{MonitorLabel: "A", Address: "1.2.3.4", Blocklist: "ZEN"},
			{MonitorLabel: "B", Address: "5.6.7.8", Blocklist: "PSBL"},
		},
	}
	subject := digest.Build().Subject
	if subject != "Acme: 2 new listings, 1 delisted" {
		t.Fatalf("subject = %q", subject)
	}

	single := ListingAlertDigest{
		ListedCount: 1,
		Listed: []ListingAlertLine{
			{Address: "1.2.3.4", Blocklist: "ZEN", Headline: "First seen listed: now"},
		},
	}
	if _, ok := single.singleLine(); !ok {
		t.Fatal("expected single-line digest")
	}

	groupedClear := ListingAlertDigest{
		DelistedCount: 1,
		Changes: []ListingAlertLine{
			{Grouped: true, CurrentState: "clear", MonitorLabel: "mx", Address: "1.2.3.4", Blocklist: "ZEN"},
		},
	}
	if got := groupedClear.Build().Subject; got != "Now clear: mx (1.2.3.4) on ZEN" {
		t.Fatalf("grouped clear subject = %q", got)
	}

	groupedListed := ListingAlertDigest{
		ListedCount: 1,
		Changes: []ListingAlertLine{
			{Grouped: true, CurrentState: "listed", Address: "1.2.3.4", Blocklist: "ZEN"},
		},
	}
	if got := groupedListed.Build().Subject; got != "Still listed: 1.2.3.4 on ZEN" {
		t.Fatalf("grouped listed subject = %q", got)
	}

	line := ListingAlertLine{Grouped: true, CurrentState: "weird", Address: "1.2.3.4", Blocklist: "ZEN"}
	if got := line.subject(); got != "Listing changes: 1.2.3.4 on ZEN" {
		t.Fatalf("unknown grouped subject = %q", got)
	}
}
