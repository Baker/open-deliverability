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
}
