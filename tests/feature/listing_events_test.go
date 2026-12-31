package feature_test

import (
	"net"
	"net/netip"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/dnsbl"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

// Production monitors run about every 30 minutes; each check is its own sweep.
const monitorScheduleGap = 30 * time.Minute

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
	if events[1].Source != models.ListingEventSourceLive {
		t.Fatalf("delist source = %s, want live", events[1].Source)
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
	if events[0].Source != models.ListingEventSourceInitial {
		t.Fatalf("source = %s, want initial", events[0].Source)
	}
}

func TestRelistAfterConfirmedDelistKeepsDelistAndAddsLiveListed(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.207", LastStatus: "unknown"}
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
	check := func() {
		client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
		client.Travel(time.Minute)
	}
	check()
	dns.hosts = nil
	check()
	check()
	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.4")}}
	check()

	events := listingEvents(t, client, ip, zen)
	if len(events) != 3 {
		t.Fatalf("events = %+v", events)
	}
	if events[0].Kind != models.ListingEventListed || events[1].Kind != models.ListingEventDelisted || events[2].Kind != models.ListingEventListed {
		t.Fatalf("kinds = %s, %s, %s", events[0].Kind, events[1].Kind, events[2].Kind)
	}
	if events[2].Source != models.ListingEventSourceLive {
		t.Fatalf("relisted source = %s, want live", events[2].Source)
	}
}

func TestStaleDelistIsRemovedWhenListingIsOpenAgain(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.208", LastStatus: "unknown"}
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
	sweep := func() {
		client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
		client.Travel(monitorScheduleGap)
	}
	sweep()
	dns.hosts = nil
	sweep()
	sweep()

	checks := zenChecks(t, client, ip, zen)
	events := listingEvents(t, client, ip, zen)
	if len(events) != 2 || events[0].Kind != models.ListingEventListed || events[1].Kind != models.ListingEventDelisted {
		t.Fatalf("events = %+v, want listed then delist", events)
	}
	delistID := events[1].ID
	confirmingClean := checks[2]

	listedSameSweep := models.BlocklistCheck{
		BlocklistID: zen.ID,
		Status:      dnsbl.Listed,
		CheckedAt:   confirmingClean.CheckedAt.Add(20 * time.Second),
		ReturnCode:  strPtr("127.0.0.2"),
	}
	if err := model.CreateRelated(client.Context(), &ip, &listedSameSweep, "checks"); err != nil {
		t.Fatal(err)
	}
	if err := actions.SyncListingEvents(client.Context(), ip.MorphName(), ip.ID, map[int64]int64{zen.ID: listedSameSweep.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.ListingEvent]().WhereEq("id", delistID).First(client.Context()); !db.IsNotFound(err) {
		t.Fatalf("stale delist should be removed, err=%v", err)
	}

	dns.hosts = nil
	sweep()
	sweep()
	events = listingEvents(t, client, ip, zen)
	if len(events) != 2 || events[1].Kind != models.ListingEventDelisted {
		t.Fatalf("events = %+v, want listed and confirmed delist", events)
	}
	keptDelistID := events[1].ID

	client.Travel(monitorScheduleGap)
	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.10")}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	events = listingEvents(t, client, ip, zen)
	if len(events) != 3 {
		t.Fatalf("events = %+v, want listed, kept delist, relisted", events)
	}
	if events[1].Kind != models.ListingEventDelisted || events[1].ID != keptDelistID {
		t.Fatalf("earlier confirmed delist should remain: %+v", events[1])
	}
	if events[2].Kind != models.ListingEventListed || events[2].Source != models.ListingEventSourceLive {
		t.Fatalf("relisted = %+v, want live listed", events[2])
	}
	_ = delistID // pruned stale delist from same-sweep relist
}

func TestDomainTargetWritesListingEvents(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "listed.example.test", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	list, err := model.Query[models.Blocklist]().WhereEq("zone", "dbl.spamhaus.org").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("domain", "dbl.spamhaus.org", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()

	events, err := model.Query[models.ListingEvent]().
		WhereEq("target_type", domain.MorphName()).
		WhereEq("target_id", domain.ID).
		WhereEq("blocklist_id", list.ID).
		Get(client.Context())
	if err != nil || len(events) != 1 || events[0].Kind != models.ListingEventListed {
		t.Fatalf("events = %+v err=%v", events, err)
	}
	if events[0].Source != models.ListingEventSourceInitial {
		t.Fatalf("source = %s, want initial", events[0].Source)
	}
}

func TestBackfillMarksHistoricalEventsOnFirstSync(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.209", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	when := date.Now(client.Context())
	checks := []models.BlocklistCheck{
		{BlocklistID: zen.ID, Status: dnsbl.Listed, CheckedAt: when, ReturnCode: strPtr("127.0.0.2")},
		{BlocklistID: zen.ID, Status: dnsbl.Clean, CheckedAt: when.Add(monitorScheduleGap)},
		{BlocklistID: zen.ID, Status: dnsbl.Clean, CheckedAt: when.Add(2 * monitorScheduleGap)},
	}
	for i := range checks {
		if err := model.CreateRelated(client.Context(), &ip, &checks[i], "checks"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.From(client.Context()).ExecContext(client.Context(), `
		INSERT INTO listing_sync_watermarks (target_type, target_id, blocklist_id, last_synced_check_id, last_synced_at, created_at, updated_at)
		SELECT target_type, target_id, blocklist_id, MAX(id), MAX(checked_at), CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM blocklist_checks
		WHERE target_id = ? AND blocklist_id = ?
		GROUP BY target_type, target_id, blocklist_id`, ip.ID, zen.ID); err != nil {
		t.Fatal(err)
	}
	client.Travel(3 * monitorScheduleGap)
	zenHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		zenHost: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	events := listingEvents(t, client, ip, zen)
	if len(events) != 3 {
		t.Fatalf("events = %+v, want three", events)
	}
	want := []struct {
		kind, source string
	}{
		{models.ListingEventListed, models.ListingEventSourceBackfill},
		{models.ListingEventDelisted, models.ListingEventSourceBackfill},
		{models.ListingEventListed, models.ListingEventSourceLive},
	}
	for i, event := range events {
		if event.Kind != want[i].kind || event.Source != want[i].source {
			t.Fatalf("event[%d] = kind %s source %s, want %s %s", i, event.Kind, event.Source, want[i].kind, want[i].source)
		}
	}
}

func TestCleanThenListedMarksLiveAtMonitorSchedule(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.211", LastStatus: "unknown"}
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
	dns := &scriptedDNS{hosts: map[string][]netip.Addr{}}
	services.From(client.Context()).DNS = dns
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(monitorScheduleGap)
	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	events := listingEvents(t, client, ip, zen)
	if len(events) != 1 || events[0].Kind != models.ListingEventListed {
		t.Fatalf("events = %+v", events)
	}
	if events[0].Source != models.ListingEventSourceLive {
		t.Fatalf("source = %s, want live", events[0].Source)
	}
}

func TestListedTwoCleansMarksDelistLiveAtMonitorSchedule(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.212", LastStatus: "unknown"}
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
	client.Travel(monitorScheduleGap)
	dns.hosts = nil
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(monitorScheduleGap)
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	checks := zenChecks(t, client, ip, zen)
	events := listingEvents(t, client, ip, zen)
	if len(events) != 2 {
		t.Fatalf("events = %+v", events)
	}
	if !events[1].OccurredAt.Equal(checks[1].CheckedAt) {
		t.Fatalf("delist occurred_at = %s, want first clean %s", events[1].OccurredAt, checks[1].CheckedAt)
	}
	if events[1].Source != models.ListingEventSourceLive {
		t.Fatalf("delist source = %s, want live", events[1].Source)
	}
}

func TestErrorThenListedMarksInitialAtMonitorSchedule(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.213", LastStatus: "unknown"}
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
	dns.fail = map[string]error{zenHost: &net.DNSError{Err: "timeout", Name: zenHost, IsTimeout: true}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.Travel(monitorScheduleGap)
	dns.fail = nil
	dns.hosts = map[string][]netip.Addr{zenHost: {netip.MustParseAddr("127.0.0.2")}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	events := listingEvents(t, client, ip, zen)
	if len(events) != 1 || events[0].Kind != models.ListingEventListed {
		t.Fatalf("events = %+v", events)
	}
	if events[0].Source != models.ListingEventSourceInitial {
		t.Fatalf("source = %s, want initial", events[0].Source)
	}
}

func TestErrorDuringOpenListingKeepsListedEvent(t *testing.T) {
	client := tests.New(t)
	client.Seed("blocklists")
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.210", LastStatus: "unknown"}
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
	dns.fail = map[string]error{zenHost: &net.DNSError{Err: "timeout", Name: zenHost, IsTimeout: true}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	events := listingEvents(t, client, ip, zen)
	if len(events) != 1 || events[0].Kind != models.ListingEventListed {
		t.Fatalf("events = %+v", events)
	}
	if events[0].Source != models.ListingEventSourceInitial {
		t.Fatalf("source = %s, want initial", events[0].Source)
	}
}

func strPtr(s string) *string { return &s }
