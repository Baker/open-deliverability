package actions

import (
	"strings"
	"testing"
	"time"

	"context"

	"app/models"
)

func TestDisplayLabel(t *testing.T) {
	if got := displayLabel(monitorRef{target: "203.0.113.1"}); got != "203.0.113.1" {
		t.Fatalf("got %q", got)
	}
	if got := displayLabel(monitorRef{target: "203.0.113.1", display: "Mail"}); got != "Mail" {
		t.Fatalf("got %q", got)
	}
}

func TestReturnCodeText(t *testing.T) {
	if returnCodeText(nil) != "" {
		t.Fatal("nil return code")
	}
	s := " 127.0.0.2 "
	if got := returnCodeText(&s); got != "127.0.0.2" {
		t.Fatalf("got %q", got)
	}
}

func TestListingAlertNotePrefersCheckNote(t *testing.T) {
	check := models.BlocklistCheck{Note: "  custom  "}
	if got := listingAlertNote("zen.spamhaus.org", check, "127.0.0.2"); got != "custom" {
		t.Fatalf("got %q", got)
	}
}

func TestListingAlertNoteResolverFallback(t *testing.T) {
	check := models.BlocklistCheck{
		Blocklist: &models.Blocklist{Zone: "multi.uribl.com"},
	}
	got := listingAlertNote("", check, "127.0.0.2")
	if got != "black" {
		t.Fatalf("got %q", got)
	}
}

func TestListingAlertNoteEmptyWhenNoData(t *testing.T) {
	if listingAlertNote("", models.BlocklistCheck{}, "") != "" {
		t.Fatal("expected empty")
	}
}

func TestDelistDurationUsesOccurredAtNotSendTime(t *testing.T) {
	from := time.Date(2026, 3, 1, 15, 0, 0, 0, time.UTC)
	delist := from.Add(time.Hour)
	send := delist.Add(6 * time.Hour)
	if got := formatListingDuration(from, delist, false); got != "Listed for 1 hour" {
		t.Fatalf("delist span: %q", got)
	}
	if got := formatListingDuration(from, send, false); got != "Listed for 7 hours" {
		t.Fatalf("send-time span would be: %q", got)
	}
}

func TestFormatListingDuration(t *testing.T) {
	from := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	until := from.Add(2 * time.Hour)
	if got := formatListingDuration(from, until, false); got != "Listed for 2 hours" {
		t.Fatalf("got %q", got)
	}
	if got := formatListingDuration(from, until, true); got != "Listed for at least 2 hours" {
		t.Fatalf("got %q", got)
	}
	if formatListingDuration(time.Time{}, until, false) != "" {
		t.Fatal("zero from")
	}
	if formatListingDuration(until, from, false) != "" {
		t.Fatal("until before from")
	}
}

func TestHumanDuration(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{30 * time.Second, "under a minute"},
		{time.Minute, "1 minute"},
		{45 * time.Minute, "45 minutes"},
		{time.Hour, "1 hour"},
		{3 * time.Hour, "3 hours"},
		{26 * time.Hour, "1 day"},
		{50 * time.Hour, "2 days"},
	}
	for _, tc := range tests {
		if got := humanDuration(tc.d); got != tc.want {
			t.Fatalf("%v: got %q want %q", tc.d, got, tc.want)
		}
	}
}

func TestListedHeadlineForLiveSource(t *testing.T) {
	ctx := context.Background()
	when := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	asOf := when.Add(time.Hour)
	event := models.ListingEvent{Source: models.ListingEventSourceLive, OccurredAt: when, DetectedAt: asOf}
	headline, duration := listedHeadlineAndDuration(ctx, event, asOf)
	if !strings.Contains(headline, "First seen listed:") {
		t.Fatalf("headline=%q", headline)
	}
	if duration == "" {
		t.Fatal("expected duration")
	}
}
