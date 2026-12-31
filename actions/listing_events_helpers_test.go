package actions

import (
	"context"
	"errors"
	"testing"
	"time"

	"app/dnsbl"
	"app/models"
)

func TestSyncListingEventsUsesContextOverride(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	called := false
	ctx = ContextWithSyncListingEventsForTest(ctx, func(_ context.Context, targetType string, targetID int64, newChecks map[int64]int64) error {
		called = true
		if targetType != "monitored_ip" || targetID != 42 || newChecks[7] != 8 {
			t.Fatalf("override got %q %d %v", targetType, targetID, newChecks)
		}
		return nil
	})
	if err := SyncListingEvents(ctx, "monitored_ip", 42, map[int64]int64{7: 8}); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("expected context override to run")
	}

	errWant := errors.New("sync override err")
	ctx = ContextWithSyncListingEventsForTest(ctx, func(context.Context, string, int64, map[int64]int64) error {
		return errWant
	})
	if err := SyncListingEvents(ctx, "monitored_ip", 1, map[int64]int64{1: 2}); !errors.Is(err, errWant) {
		t.Fatalf("err = %v, want %v", err, errWant)
	}
}

func TestRecoverySourceBranches(t *testing.T) {
	when := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	since := when.Add(-time.Hour)
	if got := recoverySource(models.ListingEventSourceBackfill, true, when.Add(-2*time.Hour), since, true, false, false); got != models.ListingEventSourceBackfill {
		t.Fatalf("old backfill = %q", got)
	}
	if got := recoverySource(models.ListingEventSourceBackfill, true, when, since, true, false, true); got != models.ListingEventSourceRecovered {
		t.Fatalf("open backfill = %q", got)
	}
	if got := recoverySource(models.ListingEventSourceLive, false, when, since, true, true, true); got != models.ListingEventSourceLive {
		t.Fatalf("not recovering = %q", got)
	}
	if got := recoverySource(models.ListingEventSourceInitial, true, when, since, false, true, true); got != models.ListingEventSourceRecovered {
		t.Fatalf("initial recovering = %q", got)
	}
	if got := recoverySource(models.ListingEventSourceBackfill, true, when.Add(2*time.Hour), since, true, false, false); got != models.ListingEventSourceRecovered {
		t.Fatalf("since backfill = %q", got)
	}
}

func TestListedEventSourceInitial(t *testing.T) {
	when := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	checks := []models.BlocklistCheck{{ID: 1, Status: dnsbl.Listed, CheckedAt: when}}
	starts := map[int64]struct{}{occurredAtKey(when): {}}
	if got := listedEventSource(checks, 1, when, map[int64]struct{}{}, starts); got != models.ListingEventSourceInitial {
		t.Fatalf("initial = %q", got)
	}
}

func TestSpanStartKeysAndHasStartAt(t *testing.T) {
	when := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	open := map[int64]*Listing{1: {StartedAt: when}}
	keys := spanStartKeys(open, nil)
	if !hasStartAt(keys, when) {
		t.Fatal("expected start key")
	}
}

func TestChecksWithoutIDAndEnabledChecks(t *testing.T) {
	checks := []models.BlocklistCheck{
		{ID: 1, Status: dnsbl.Listed},
		{ID: 2, Status: dnsbl.Listed, Blocklist: &models.Blocklist{Enabled: false}},
	}
	if len(checksWithoutID(checks, 0)) != 2 {
		t.Fatal("id 0 should keep all")
	}
	if len(checksWithoutID(checks, 1)) != 1 || checksWithoutID(checks, 1)[0].ID != 2 {
		t.Fatal("should drop id 1")
	}
	if len(enabledChecks(checks)) != 1 || enabledChecks(checks)[0].ID != 1 {
		t.Fatal("should drop disabled blocklist check")
	}
}

func TestDelistClosedAt(t *testing.T) {
	end := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	closed := []Listing{{StartedAt: end.Add(-time.Hour), EndedAt: &end}}
	if !delistClosedAt(closed, end) {
		t.Fatal("expected closed at")
	}
	if delistClosedAt(nil, end) {
		t.Fatal("empty closed")
	}
}
