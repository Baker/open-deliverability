package actions

import (
	"strings"
	"testing"

	"app/models"
)

func TestGroupedBucketSummary(t *testing.T) {
	zen := "Spamhaus ZEN"
	got := groupedBucketSummary(2, 1, models.ListingAlertStateListed, zen)
	if !strings.Contains(got, "listed 2 times") || !strings.Contains(got, "delisted 1 time") {
		t.Fatalf("activity: %q", got)
	}
	if !strings.Contains(got, "currently listed on "+zen) {
		t.Fatalf("state listed: %q", got)
	}

	got = groupedBucketSummary(0, 0, models.ListingAlertStateClear, zen)
	if got != "currently clear on "+zen {
		t.Fatalf("clear with name: %q", got)
	}

	got = groupedBucketSummary(0, 0, models.ListingAlertStateClear, "")
	if got != "currently clear" {
		t.Fatalf("clear bare: %q", got)
	}

	got = groupedBucketSummary(1, 0, models.ListingAlertStateListed, zen)
	if got != "listed 1 time; currently listed on "+zen {
		t.Fatalf("single listed: %q", got)
	}

	got = groupedBucketSummary(0, 3, models.ListingAlertStateClear, zen)
	if got != "delisted 3 times; currently clear on "+zen {
		t.Fatalf("delisted only: %q", got)
	}

	got = groupedBucketSummary(2, 0, models.ListingAlertStateListed, "")
	if got != "listed 2 times; currently listed" {
		t.Fatalf("listed without blocklist name: %q", got)
	}

	got = groupedBucketSummary(1, 0, models.ListingAlertStateUnknown, zen)
	if !strings.Contains(got, "status unknown") {
		t.Fatalf("unknown state: %q", got)
	}
}
