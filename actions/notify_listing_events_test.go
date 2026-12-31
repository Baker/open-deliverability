package actions

import (
	"context"
	"testing"
	"time"

	"app/mails"
	"app/models"
)

func TestDigestCountsUsesGroupedPlanTotals(t *testing.T) {
	plans := []bucketPlan{
		{
			changes:   []mails.ListingAlertLine{{Headline: "grouped"}},
			listedN:   2,
			delistedN: 1,
			lastState: models.ListingAlertStateListed,
		},
	}
	lc, dc := digestCounts(nil, nil, nil, nil, plans)
	if lc != 2 || dc != 1 {
		t.Fatalf("counts = %d listed, %d delisted; want 2, 1", lc, dc)
	}
}

func TestDigestCountsClearOnlyGroupedLine(t *testing.T) {
	plans := []bucketPlan{
		{
			changes:   []mails.ListingAlertLine{{Headline: "clear"}},
			lastState: models.ListingAlertStateClear,
		},
	}
	_, dc := digestCounts(nil, nil, nil, nil, plans)
	if dc != 1 {
		t.Fatalf("delisted count = %d, want 1", dc)
	}
}

func TestDigestCountsChangesFallback(t *testing.T) {
	changes := []mails.ListingAlertLine{
		{CurrentState: models.ListingAlertStateClear},
		{CurrentState: models.ListingAlertStateListed},
	}
	lc, dc := digestCounts(nil, nil, nil, changes, nil)
	if lc != 1 || dc != 1 {
		t.Fatalf("counts = %d listed, %d delisted; want 1, 1", lc, dc)
	}
}

func TestListingAlertSendFailErrorNonNil(t *testing.T) {
	if listingAlertSendFailErr() == nil || ListingAlertSendFailError() == nil {
		t.Fatal("expected error")
	}
}

func TestReleaseListingEventClaimsEmpty(t *testing.T) {
	if err := releaseListingEventClaims(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if err := markDigestCompleted(context.Background(), nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := markSuppressed(context.Background(), nil, time.Now()); err != nil {
		t.Fatal(err)
	}
}
