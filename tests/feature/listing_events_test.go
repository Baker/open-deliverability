package feature_test

import (
	"net/netip"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/dnsbl"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func zenChecks(t *testing.T, client *laraveltest.Client, ip models.MonitoredIP, zen models.Blocklist) []models.BlocklistCheck {
	t.Helper()
	rows, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", ip.MorphName()).
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		Oldest("checked_at").
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func listingEvents(t *testing.T, client *laraveltest.Client, ip models.MonitoredIP, zen models.Blocklist) []models.ListingEvent {
	t.Helper()
	rows, err := model.Query[models.ListingEvent]().
		WhereEq("target_type", ip.MorphName()).
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		Oldest("occurred_at").
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestListedCleanListedLeavesOneListedEvent(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.201", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{}
	services.From(client.Context()).DNS = dns
	check := func() {
		client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
		client.Travel(time.Minute)
	}

	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}
	check()
	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.4")}}
	check()
	dns.hosts = nil
	check()
	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.10")}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	checks := zenChecks(t, client, ip, zen)
	if len(checks) != 4 {
		t.Fatalf("zen checks = %d", len(checks))
	}
	events := listingEvents(t, client, ip, zen)
	if len(events) != 1 {
		t.Fatalf("events = %+v, want one listed", events)
	}
	if events[0].Kind != models.ListingEventListed {
		t.Fatalf("kind = %s", events[0].Kind)
	}
	if !events[0].OccurredAt.Equal(checks[0].CheckedAt) {
		t.Fatalf("occurred_at = %s, want %s", events[0].OccurredAt, checks[0].CheckedAt)
	}
}

func TestTwoCleanChecksWriteOneDelistAtFirstClean(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.202", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	dns := &scriptedDNS{hosts: map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}}
	services.From(client.Context()).DNS = dns
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(time.Minute)

	dns.hosts = nil
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(time.Minute)
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	checks := zenChecks(t, client, ip, zen)
	if len(checks) != 3 || checks[1].Status != dnsbl.Clean || checks[2].Status != dnsbl.Clean {
		t.Fatalf("checks = %+v", checks)
	}
	events := listingEvents(t, client, ip, zen)
	if len(events) != 2 {
		t.Fatalf("events = %+v", events)
	}
	if events[0].Kind != models.ListingEventListed || events[1].Kind != models.ListingEventDelisted {
		t.Fatalf("kinds = %s, %s", events[0].Kind, events[1].Kind)
	}
	if !events[1].OccurredAt.Equal(checks[1].CheckedAt) {
		t.Fatalf("delist occurred_at = %s, want first clean %s", events[1].OccurredAt, checks[1].CheckedAt)
	}
}

func TestLookupErrorsWriteNoListingEvents(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.203", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = pausingDNS{host: zenHost}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	n, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", zen.ID).
		Count(client.Context())
	if err != nil || n != 0 {
		t.Fatalf("events = %d err=%v", n, err)
	}
}

func TestDisabledListsWriteNoListingEvents(t *testing.T) {
	client := tests.New(t)
	admin, team := member(client, true)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.204", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ipv4", "psbl.surriel.com", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID), url.Values{"enabled": {"false"}}).
		AssertRedirect("/admin/blocklists")
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	n, err := model.Query[models.ListingEvent]().
		WhereEq("target_id", ip.ID).
		WhereEq("blocklist_id", psbl.ID).
		Count(client.Context())
	if err != nil || n != 0 {
		t.Fatalf("events = %d err=%v", n, err)
	}
}

func TestListingEventsAreIdempotentWhenChecksRepeat(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.205", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		zenHost: {netip.MustParseAddr("127.0.0.2")},
	}}
	for range 2 {
		client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
		client.Travel(time.Minute)
	}
	events := listingEvents(t, client, ip, zen)
	if len(events) != 1 {
		t.Fatalf("events = %+v", events)
	}
}

func TestFirstCheckAlreadyListedWritesOneListedEvent(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.206", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		zenHost: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	checks := zenChecks(t, client, ip, zen)
	events := listingEvents(t, client, ip, zen)
	if len(events) != 1 || events[0].Kind != models.ListingEventListed {
		t.Fatalf("events = %+v", events)
	}
	if !events[0].OccurredAt.Equal(checks[0].CheckedAt) {
		t.Fatalf("occurred_at = %s, want %s", events[0].OccurredAt, checks[0].CheckedAt)
	}
	if events[0].DetectedAt.Before(checks[0].CheckedAt) {
		t.Fatalf("detected_at = %s before check %s", events[0].DetectedAt, checks[0].CheckedAt)
	}
}
