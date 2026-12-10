package feature_test

import (
	"context"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/seeders"
	"app/dnsbl"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func TestThePublicFleetIsSeeded(t *testing.T) {
	client := tests.New(t)
	n, err := model.Query[models.Blocklist]().Count(client.Context())
	if err != nil || n != len(seeders.Catalog) {
		t.Fatalf("lists = %d, catalog = %d, err = %v", n, len(seeders.Catalog), err)
	}
	for _, zone := range []string{
		"zen.spamhaus.org", "bl.spamcop.net", "b.barracudacentral.org", "psbl.surriel.com",
		"dbl.spamhaus.org", "multi.surbl.org", "multi.uribl.com",
		"bl.0spam.org", "dbl.0spam.org",
	} {
		ok, err := model.Query[models.Blocklist]().WhereEq("zone", zone).Exists(client.Context())
		if err != nil || !ok {
			t.Fatalf("%s missing: %v", zone, err)
		}
	}
	if err := seeders.Blocklists(client.Context()); err != nil {
		t.Fatal(err)
	}
	again, err := model.Query[models.Blocklist]().Count(client.Context())
	if err != nil || again != n {
		t.Fatalf("seed again = %d, want %d", again, n)
	}
	both, err := model.Query[models.Blocklist]().WhereEq("zone", "dnsbl.spfbl.net").Count(client.Context())
	if err != nil || both != 2 {
		t.Fatalf("spfbl rows = %d err=%v", both, err)
	}
}

func TestAnAdminCanToggleABlockList(t *testing.T) {
	client := tests.New(t)
	admin, _ := member(client, true)
	user, _ := member(client, false)
	list, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/admin/blocklists").AssertForbidden()
	client.ActingAs(&user).Post("/admin/blocklists/"+itoa(list.ID), url.Values{"enabled": {"false"}}).AssertForbidden()

	client.ActingAs(&admin).Get("/admin/blocklists").AssertOK().AssertInertia("Admin/Blocklists").
		AssertSee("Spamhaus ZEN").
		AssertSee("PSBL")
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(list.ID), url.Values{"enabled": {"false"}}).
		AssertRedirect("/admin/blocklists")
	stored, err := model.Find[models.Blocklist](client.Context(), list.ID)
	if err != nil || stored.Enabled {
		t.Fatalf("enabled = %v err=%v", stored.Enabled, err)
	}
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(list.ID), url.Values{"enabled": {"true"}}).
		AssertRedirect("/admin/blocklists")
	stored, err = model.Find[models.Blocklist](client.Context(), list.ID)
	if err != nil || !stored.Enabled {
		t.Fatalf("enabled = %v err=%v", stored.Enabled, err)
	}
}

func TestADisabledListLeavesTheMonitorAndTheDashboard(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Address: "203.0.113.50", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ip", "psbl.surriel.com", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	before, err := model.Query[models.BlocklistCheck]().WhereEq("blocklist_id", psbl.ID).Count(client.Context())
	if err != nil || before != 1 {
		t.Fatalf("psbl checks = %d err=%v", before, err)
	}
	listed, err := model.Find[models.MonitoredIP](client.Context(), ip.ID)
	if err != nil || listed.LastStatus != dnsbl.Listed {
		t.Fatalf("last status = %s err=%v", listed.LastStatus, err)
	}

	admin, _ := member(client, true)
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID), url.Values{"enabled": {"false"}}).
		AssertRedirect("/admin/blocklists")
	cleared, err := model.Find[models.MonitoredIP](client.Context(), ip.ID)
	if err != nil || cleared.LastStatus != dnsbl.Clean {
		t.Fatalf("last status after disable = %s err=%v", cleared.LastStatus, err)
	}
	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("counts.listed_ips", 0).
		AssertProp("checks.0.status", "clean").
		AssertProp("checks.0.listed", 0)
	client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
		AssertProp("monitor.last_status", "clean")
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID), url.Values{"enabled": {"true"}}).
		AssertRedirect("/admin/blocklists")
	restored, err := model.Find[models.MonitoredIP](client.Context(), ip.ID)
	if err != nil || restored.LastStatus != dnsbl.Listed {
		t.Fatalf("last status after enable = %s err=%v", restored.LastStatus, err)
	}
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID), url.Values{"enabled": {"false"}}).
		AssertRedirect("/admin/blocklists")
	services.From(client.Context()).DNS = mapDNS{}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	after, err := model.Query[models.BlocklistCheck]().WhereEq("blocklist_id", psbl.ID).Count(client.Context())
	if err != nil || after != 1 {
		t.Fatalf("psbl checks after disable = %d err=%v", after, err)
	}

	ips := enabledCount(t, client, "ip")
	client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
		AssertProp("checks.3.blocklist.zone", "bl.0spam.org").
		AssertPropMissing("checks."+strconv.Itoa(ips)).
		AssertProp("listings.0.zone", "psbl.surriel.com")
	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("checks.0.listed", 0).
		AssertProp("checks.0.total", ips).
		AssertProp("checks.0.status", "clean")
}

func TestATimedOutLookupStoresTheReason(t *testing.T) {
	client := tests.New(t)
	admin, team := member(client, true)
	ip := models.MonitoredIP{TeamID: team.ID, Address: "203.0.113.60", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ip", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = pausingDNS{host: host}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	row, err := model.Query[models.BlocklistCheck]().WhereEq("blocklist_id", zen.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Status != dnsbl.Error || row.Error == nil || *row.Error != "timed out" || row.DurationMS < 1 {
		t.Fatalf("check = %+v", row)
	}
	updated, err := model.Find[models.MonitoredIP](client.Context(), ip.ID)
	if err != nil || updated.LastStatus != dnsbl.Clean {
		t.Fatalf("last status = %s err=%v", updated.LastStatus, err)
	}
	client.ActingAs(&admin).Get("/admin/blocklists").AssertOK().
		AssertSee("timed out").
		AssertSee(`"queries":1,"errors":1`)
}

func TestRollupTreatsOneFailureAsCleanAndEveryFailureAsError(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	listed := models.MonitoredIP{TeamID: team.ID, Address: "203.0.113.70", LastStatus: "unknown"}
	mixed := models.MonitoredIP{TeamID: team.ID, Address: "203.0.113.71", LastStatus: "unknown"}
	failed := models.MonitoredIP{TeamID: team.ID, Address: "203.0.113.72", LastStatus: "unknown"}
	for _, ip := range []*models.MonitoredIP{&listed, &mixed, &failed} {
		if err := model.Create(client.Context(), ip); err != nil {
			t.Fatal(err)
		}
	}
	zen, err := dnsbl.Host("ip", "zen.spamhaus.org", listed.Address)
	if err != nil {
		t.Fatal(err)
	}
	spamcop, err := dnsbl.Host("ip", "bl.spamcop.net", listed.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = &scriptedDNS{
		hosts: map[string][]netip.Addr{zen: {netip.MustParseAddr("127.0.0.2")}},
		fail:  map[string]error{spamcop: &net.DNSError{Err: "timeout", Name: spamcop, IsTimeout: true}},
	}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &listed.ID}).AssertSucceeded()

	mixedHost, err := dnsbl.Host("ip", "zen.spamhaus.org", mixed.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = &scriptedDNS{
		fail: map[string]error{mixedHost: &net.DNSError{Err: "timeout", Name: mixedHost, IsTimeout: true}},
	}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &mixed.ID}).AssertSucceeded()
	services.From(client.Context()).DNS = failDNS{}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &failed.ID}).AssertSucceeded()

	got := map[int64]string{}
	for _, ip := range []models.MonitoredIP{listed, mixed, failed} {
		row, err := model.Find[models.MonitoredIP](client.Context(), ip.ID)
		if err != nil {
			t.Fatal(err)
		}
		got[ip.ID] = row.LastStatus
	}
	if got[listed.ID] != dnsbl.Listed || got[mixed.ID] != dnsbl.Clean || got[failed.ID] != dnsbl.Error {
		t.Fatalf("statuses = %v", got)
	}
}

type pausingDNS struct {
	host string
}

func (p pausingDNS) Lookup(_ context.Context, host string) ([]netip.Addr, error) {
	if host == p.host {
		time.Sleep(20 * time.Millisecond)
		return nil, &net.DNSError{Err: "timeout", Name: host, IsTimeout: true}
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

type failDNS struct{}

func TestTurningEveryListOffDropsTheDashboardScan(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	admin, _ := member(client, true)
	ip := models.MonitoredIP{TeamID: team.ID, Address: "203.0.113.80", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ip", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	lists, err := model.Query[models.Blocklist]().Get(client.Context())
	if err != nil || len(lists) == 0 {
		t.Fatal(err)
	}
	for i := range lists[:len(lists)-1] {
		if err := model.Update(client.Context(), &lists[i], db.Values{"enabled": false}); err != nil {
			t.Fatal(err)
		}
	}
	last := lists[len(lists)-1]
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(last.ID), url.Values{"enabled": {"false"}}).
		AssertRedirect("/admin/blocklists")

	cleared, err := model.Find[models.MonitoredIP](client.Context(), ip.ID)
	if err != nil || cleared.LastStatus != "unknown" {
		t.Fatalf("last status = %s err=%v", cleared.LastStatus, err)
	}
	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("counts.listed_ips", 0).
		AssertProp("checks", []any{})
}

func (failDNS) Lookup(context.Context, string) ([]netip.Addr, error) {
	return nil, &net.DNSError{Err: "server misbehaving", IsTemporary: true}
}
