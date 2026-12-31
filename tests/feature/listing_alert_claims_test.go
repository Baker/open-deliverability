package feature_test

import (
	"net/netip"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/dnsbl"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

func TestListingAlertReclaimsStaleClaimAfterCrash(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user, team := member(client, false)
	withEmail(t, client, user, "stale-claim@example.com")
	ip, _ := listingListed(t, client, team, "203.0.113.91")

	event, err := model.Query[models.ListingEvent]().WhereEq("target_id", ip.ID).WhereNull("notified_at").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	stale := date.Now(client.Context()).Add(-20 * time.Minute)
	if _, err := db.Table("listing_events").WhereEq("id", event.ID).Update(client.Context(), db.Values{
		"notified_at": stale, "digest_sent_at": nil,
	}); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.NotifyListingEvents{}).AssertSucceeded()
	emails.AssertSentTimes[mails.ListingAlertDigest](1)
	reloaded, err := model.Find[models.ListingEvent](client.Context(), event.ID)
	if err != nil || reloaded.DigestSentAt == nil {
		t.Fatalf("stale claim should complete digest: %+v err=%v", reloaded, err)
	}
}

func TestListingAlertSendFailureReleasesClaim(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	_, team := member(client, false)
	_, _ = listingListed(t, client, team, "203.0.113.92")

	ctx := actions.WithListingAlertSendFail(client.Context())
	_ = actions.NotifyListingEvents(ctx)
	pending, err := model.Query[models.ListingEvent]().
		WhereNull("notified_at").
		WhereNull("digest_sent_at").
		Count(client.Context())
	if err != nil || pending == 0 {
		t.Fatalf("claim released after send failure: count=%d err=%v", pending, err)
	}
}

func TestListingSyncWatermarkPendingAfterCrashedListingSync(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.93", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns

	failCtx := actions.WithListingSyncFail(client.Context())
	services.From(failCtx).DNS = dns
	if err := actions.CheckIP(failCtx, &ip); err != nil {
		t.Fatal(err)
	}
	wm, err := model.Query[models.ListingSyncWatermark]().WhereEq("target_id", ip.ID).First(client.Context())
	if err != nil || wm.LastSyncedCheckID != 0 {
		t.Fatalf("failed listing sync should record incomplete watermark: %+v err=%v", wm, err)
	}

	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	event, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("kind", models.ListingEventListed).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Source != models.ListingEventSourceRecovered {
		t.Fatalf("listed source = %q, want recovered", event.Source)
	}
}

func TestListingSyncWatermarkPendingAfterCrashedDelistSync(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip, _ := listingListed(t, client, team, "203.0.113.94")

	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	dns.hosts = nil

	failCtx := actions.WithListingSyncFail(client.Context())
	services.From(failCtx).DNS = dns
	if err := actions.CheckIP(failCtx, &ip); err != nil {
		t.Fatal(err)
	}
	client.Travel(31 * time.Minute)
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	delist, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("kind", models.ListingEventDelisted).
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if delist.Source != models.ListingEventSourceRecovered {
		t.Fatalf("delist source = %q, want recovered", delist.Source)
	}
}

func TestListingAlertRecoveryKeepsOldHistoryAsBackfill(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.95", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	when := date.Now(client.Context())
	rc := "127.0.0.2"
	history := []models.BlocklistCheck{
		{BlocklistID: zen.ID, Status: dnsbl.Listed, CheckedAt: when, ReturnCode: &rc},
		{BlocklistID: zen.ID, Status: dnsbl.Clean, CheckedAt: when.Add(monitorScheduleGap)},
		{BlocklistID: zen.ID, Status: dnsbl.Clean, CheckedAt: when.Add(2 * monitorScheduleGap)},
	}
	for i := range history {
		if err := model.CreateRelated(client.Context(), &ip, &history[i], "checks"); err != nil {
			t.Fatal(err)
		}
	}
	client.Travel(3 * monitorScheduleGap)
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns
	failCtx := actions.WithListingSyncFail(client.Context())
	services.From(failCtx).DNS = dns
	if err := actions.CheckIP(failCtx, &ip); err != nil {
		t.Fatal(err)
	}
	if err := actions.CheckIP(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	events, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		Oldest("occurred_at").
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(events) < 3 {
		t.Fatalf("events = %+v, want at least three", events)
	}
	if events[0].Source != models.ListingEventSourceBackfill || events[0].Kind != models.ListingEventListed {
		t.Fatalf("oldest listed = %+v, want backfill", events[0])
	}
	if events[1].Source != models.ListingEventSourceBackfill || events[1].Kind != models.ListingEventDelisted {
		t.Fatalf("historical delist = %+v, want backfill", events[1])
	}
	last := events[len(events)-1]
	if last.Source != models.ListingEventSourceRecovered || last.Kind != models.ListingEventListed {
		t.Fatalf("current span = %+v, want recovered listed", last)
	}
	if events[0].OccurredAt.Equal(last.OccurredAt) {
		t.Fatal("recovered must not replace historical backfill occurred_at")
	}
}
