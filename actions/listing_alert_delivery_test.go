package actions

import (
	"strings"
	"testing"

	"app/models"
)

func TestBlocklistCheckListState(t *testing.T) {
	if got := blocklistCheckListState("listed"); got != models.ListingAlertStateListed {
		t.Fatalf("listed: %q", got)
	}
	if got := blocklistCheckListState("clean"); got != models.ListingAlertStateClear {
		t.Fatalf("clean: %q", got)
	}
	if got := blocklistCheckListState("error"); got != models.ListingAlertStateUnknown {
		t.Fatalf("error: %q", got)
	}
	if got := blocklistCheckListState(""); got != models.ListingAlertStateUnknown {
		t.Fatalf("empty: %q", got)
	}
}

func TestGroupedBucketSummary(t *testing.T) {
	zen := "Spamhaus ZEN"
	got := groupedBucketSummary(2, 1, models.ListingAlertStateListed, zen, false)
	if !strings.Contains(got, "listed 2 times") || !strings.Contains(got, "delisted 1 time") {
		t.Fatalf("activity: %q", got)
	}
	if !strings.Contains(got, "currently listed on "+zen) {
		t.Fatalf("state listed: %q", got)
	}

	got = groupedBucketSummary(0, 0, models.ListingAlertStateClear, zen, false)
	if got != "currently clear on "+zen {
		t.Fatalf("clear with name: %q", got)
	}

	got = groupedBucketSummary(0, 0, models.ListingAlertStateClear, "", false)
	if got != "currently clear" {
		t.Fatalf("clear bare: %q", got)
	}

	got = groupedBucketSummary(1, 0, models.ListingAlertStateListed, zen, false)
	if got != "listed 1 time; currently listed on "+zen {
		t.Fatalf("single listed: %q", got)
	}

	got = groupedBucketSummary(0, 3, models.ListingAlertStateClear, zen, false)
	if got != "delisted 3 times; currently clear on "+zen {
		t.Fatalf("delisted only: %q", got)
	}

	got = groupedBucketSummary(2, 0, models.ListingAlertStateListed, "", false)
	if got != "listed 2 times; currently listed" {
		t.Fatalf("listed without blocklist name: %q", got)
	}

	got = groupedBucketSummary(0, 0, models.ListingAlertStateClear, zen, true)
	if got != "currently clear on "+zen+"; latest check failed" {
		t.Fatalf("clear with failed latest check: %q", got)
	}

	got = appendLatestCheckFailedSuffix("Confirmed delist")
	if got != "Confirmed delist; latest check failed" {
		t.Fatalf("single line suffix: %q", got)
	}
	if appendLatestCheckFailedSuffix(got) != got {
		t.Fatal("suffix should be idempotent")
	}
	if appendLatestCheckFailedSuffix("") != "; latest check failed" {
		t.Fatal("empty headline suffix")
	}

	got = groupedBucketSummary(1, 0, models.ListingAlertStateUnknown, zen, false)
	if !strings.Contains(got, "status unknown") {
		t.Fatalf("unknown state: %q", got)
	}
}
