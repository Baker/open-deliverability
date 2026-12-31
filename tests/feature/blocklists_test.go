package feature_test

import (
	"context"
	"net"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/migrations"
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
		"bl.0spam.org", "dbl.0spam.org", "all.spamrats.com",
	} {
		ok, err := model.Query[models.Blocklist]().WhereEq("zone", zone).Exists(client.Context())
		if err != nil || !ok {
			t.Fatalf("%s missing: %v", zone, err)
		}
	}
	for _, zone := range []string{"spam.spamrats.com", "dyna.spamrats.com", "noptr.spamrats.com"} {
		ok, err := model.Query[models.Blocklist]().WhereEq("zone", zone).Exists(client.Context())
		if err != nil || ok {
			t.Fatalf("%s present: %v", zone, err)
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
	if err != nil || both != 3 {
		t.Fatalf("spfbl rows = %d err=%v", both, err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil || zen.DelistURL == nil || *zen.DelistURL != spamhausDelist {
		t.Fatalf("zen delist = %v err=%v", zen.DelistURL, err)
	}
	if seeders.Catalog[0].DelistURL == nil || *seeders.Catalog[0].DelistURL != spamhausDelist {
		t.Fatal("catalog is missing the Spamhaus delist URL")
	}
	for _, list := range seeders.Catalog {
		row, err := model.Query[models.Blocklist]().
			WhereEq("zone", list.Zone).
			WhereEq("kind", list.Kind).
			First(client.Context())
		if err != nil {
			t.Fatalf("%s %s: %v", list.Kind, list.Zone, err)
		}
		if row.Enabled != list.Enabled {
			t.Fatalf("%s enabled = %v, catalog = %v", list.Zone, row.Enabled, list.Enabled)
		}
		if list.DelistURL == nil {
			if row.DelistURL != nil {
				t.Fatalf("%s delist = %s, catalog is blank", list.Zone, *row.DelistURL)
			}
			continue
		}
		if row.DelistURL == nil || *row.DelistURL != *list.DelistURL {
			t.Fatalf("%s delist = %v, catalog = %s", list.Zone, row.DelistURL, *list.DelistURL)
		}
	}
}

const spamhausDelist = "https://check.spamhaus.org/listed/?searchterm={target}"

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
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.50", LastStatus: "unknown"}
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

	ips := enabledCount(t, client, "ipv4")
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
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.60", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = pausingDNS{host: host}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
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

func TestTheAdminChartsGroupLookupsByTime(t *testing.T) {
	client := tests.New(t)
	admin, team := member(client, true)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.90", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	when := date.Now(client.Context())
	reason := "timed out"
	checks := []models.BlocklistCheck{
		{BlocklistID: zen.ID, Status: dnsbl.Error, DurationMS: 80, CheckedAt: when, Error: &reason},
		{BlocklistID: zen.ID, Status: dnsbl.Clean, DurationMS: 40, CheckedAt: when},
	}
	for i := range checks {
		if err := model.CreateRelated(client.Context(), &ip, &checks[i], "checks"); err != nil {
			t.Fatal(err)
		}
	}

	id := strconv.FormatInt(zen.ID, 10)
	client.ActingAs(&admin).Get("/admin/blocklists").AssertOK().
		AssertProp("trends.day.23.queries", 2).
		AssertProp("trends.day.23.errors", 1).
		AssertProp("trends.day.23.average_ms", 60).
		AssertProp("trends.day.0.queries", 0).
		AssertPropMissing("trends.day.24").
		AssertProp("trends.week.27.queries", 2).
		AssertPropMissing("trends.week.28").
		AssertProp("trends.month.29.queries", 2).
		AssertPropMissing("trends.month.30").
		AssertProp("activity.day."+id+".queries", 2).
		AssertProp("activity.day."+id+".errors", 1).
		AssertProp("activity.day."+id+".average_ms", 60).
		AssertProp("activity.week."+id+".queries", 2).
		AssertProp("activity.month."+id+".queries", 2).
		AssertProp("standouts.day", []any{})
}

func TestAFailingListIsDrawnApartFromTheFleet(t *testing.T) {
	client := tests.New(t)
	admin, team := member(client, true)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.91", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	when := date.Now(client.Context())
	reason := "timed out"
	for range 4 {
		failed := models.BlocklistCheck{BlocklistID: zen.ID, Status: dnsbl.Error, DurationMS: 80, CheckedAt: when, Error: &reason}
		clean := models.BlocklistCheck{BlocklistID: psbl.ID, Status: dnsbl.Clean, DurationMS: 20, CheckedAt: when}
		if err := model.CreateRelated(client.Context(), &ip, &failed, "checks"); err != nil {
			t.Fatal(err)
		}
		if err := model.CreateRelated(client.Context(), &ip, &clean, "checks"); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&admin).Get("/admin/blocklists").AssertOK().
		AssertProp("standouts.day.0.name", "Spamhaus ZEN").
		AssertProp("standouts.day.0.enabled", true).
		AssertProp("standouts.day.0.points.23.queries", 4).
		AssertProp("standouts.day.0.points.23.errors", 4).
		AssertProp("standouts.week.0.name", "Spamhaus ZEN").
		AssertProp("standouts.month.0.name", "Spamhaus ZEN").
		AssertPropMissing("standouts.day.1").
		AssertProp("series.day."+itoa(psbl.ID)+".name", "PSBL").
		AssertProp("series.day."+itoa(psbl.ID)+".points.23.queries", 4).
		AssertProp("series.day."+itoa(psbl.ID)+".points.23.errors", 0).
		AssertProp("series.day."+itoa(zen.ID)+".points.23.errors", 4)
}

func TestADisabledListIsLeftOffTheChart(t *testing.T) {
	client := tests.New(t)
	admin, team := member(client, true)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.92", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &zen, db.Values{"enabled": false}); err != nil {
		t.Fatal(err)
	}
	when := date.Now(client.Context())
	reason := "timed out"
	for range 4 {
		failed := models.BlocklistCheck{BlocklistID: zen.ID, Status: dnsbl.Error, DurationMS: 80, CheckedAt: when, Error: &reason}
		if err := model.CreateRelated(client.Context(), &ip, &failed, "checks"); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&admin).Get("/admin/blocklists").AssertOK().
		AssertProp("standouts.day", []any{}).
		AssertProp("standouts.week", []any{}).
		AssertProp("standouts.month", []any{}).
		AssertProp("trends.day.23.queries", 0).
		AssertProp("activity.day."+itoa(zen.ID)+".queries", 4).
		AssertProp("series.day."+itoa(zen.ID)+".enabled", false).
		AssertProp("series.day."+itoa(zen.ID)+".points.23.queries", 4)
}

func TestAListTwiceAsSlowAsTheFleetIsDrawnApart(t *testing.T) {
	client := tests.New(t)
	admin, team := member(client, true)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.93", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	spamcop, err := model.Query[models.Blocklist]().WhereEq("zone", "bl.spamcop.net").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	when := date.Now(client.Context())
	reason := "timed out"
	for range 4 {
		slow := models.BlocklistCheck{BlocklistID: zen.ID, Status: dnsbl.Clean, DurationMS: 80, CheckedAt: when}
		failed := models.BlocklistCheck{BlocklistID: spamcop.ID, Status: dnsbl.Error, DurationMS: 20, CheckedAt: when, Error: &reason}
		if err := model.CreateRelated(client.Context(), &ip, &slow, "checks"); err != nil {
			t.Fatal(err)
		}
		if err := model.CreateRelated(client.Context(), &ip, &failed, "checks"); err != nil {
			t.Fatal(err)
		}
	}
	for range 20 {
		fast := models.BlocklistCheck{BlocklistID: psbl.ID, Status: dnsbl.Clean, DurationMS: 10, CheckedAt: when}
		if err := model.CreateRelated(client.Context(), &ip, &fast, "checks"); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&admin).Get("/admin/blocklists").AssertOK().
		AssertProp("standouts.day.0.name", "SpamCop").
		AssertProp("standouts.day.1.name", "Spamhaus ZEN").
		AssertProp("standouts.day.1.points.23.average_ms", 80).
		AssertProp("trends.day.23.queries", 28).
		AssertProp("trends.day.23.average_ms", 21).
		AssertPropMissing("standouts.day.2")
}

func TestRollupTreatsOneFailureAsCleanAndEveryFailureAsError(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	listed := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.70", LastStatus: "unknown"}
	mixed := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.71", LastStatus: "unknown"}
	failed := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.72", LastStatus: "unknown"}
	for _, ip := range []*models.MonitoredIP{&listed, &mixed, &failed} {
		if err := model.Create(client.Context(), ip); err != nil {
			t.Fatal(err)
		}
	}
	zen, err := dnsbl.Host("ipv4", "zen.spamhaus.org", listed.Address)
	if err != nil {
		t.Fatal(err)
	}
	spamcop, err := dnsbl.Host("ipv4", "bl.spamcop.net", listed.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = &scriptedDNS{
		hosts: map[string][]netip.Addr{zen: {netip.MustParseAddr("127.0.0.2")}},
		fail:  map[string]error{spamcop: &net.DNSError{Err: "timeout", Name: spamcop, IsTimeout: true}},
	}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &listed.ID}).AssertSucceeded()

	mixedHost, err := dnsbl.Host("ipv4", "zen.spamhaus.org", mixed.Address)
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
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.80", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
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

func TestAnIPv6MonitorSkipsIPv4Lists(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv6", Address: "2001:db8::1", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ipv6", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	zen4, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	zen6, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv6").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	v4, err := model.Query[models.BlocklistCheck]().WhereEq("blocklist_id", zen4.ID).Count(client.Context())
	if err != nil || v4 != 0 {
		t.Fatalf("ipv4 checks = %d err=%v", v4, err)
	}
	v6, err := model.Query[models.BlocklistCheck]().WhereEq("blocklist_id", zen6.ID).Count(client.Context())
	if err != nil || v6 != 1 {
		t.Fatalf("ipv6 checks = %d err=%v", v6, err)
	}
	total, err := model.Query[models.BlocklistCheck]().
		WhereEq("target_type", ip.MorphName()).
		WhereEq("target_id", ip.ID).
		Count(client.Context())
	if err != nil || total != enabledCount(t, client, "ipv6") {
		t.Fatalf("checks = %d, ipv6 lists = %d, err=%v", total, enabledCount(t, client, "ipv6"), err)
	}
	stored, err := model.Find[models.MonitoredIP](client.Context(), ip.ID)
	if err != nil || stored.LastStatus != dnsbl.Listed {
		t.Fatalf("last status = %s err=%v", stored.LastStatus, err)
	}
}

func TestACreatedListIsQueried(t *testing.T) {
	client := tests.New(t)
	admin, team := member(client, true)
	client.ActingAs(&admin).Post("/admin/blocklists", url.Values{
		"name":        {"Example"},
		"kind":        {"ipv4"},
		"zone":        {"bl.example.test"},
		"test_target": {"127.0.0.2"},
	}).AssertRedirect("/admin/blocklists")

	list, err := model.Query[models.Blocklist]().WhereEq("zone", "bl.example.test").First(client.Context())
	if err != nil || !list.Enabled || list.Kind != "ipv4" {
		t.Fatalf("list = %+v err=%v", list, err)
	}
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.90", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ipv4", "bl.example.test", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	row, err := model.Query[models.BlocklistCheck]().WhereEq("blocklist_id", list.ID).First(client.Context())
	if err != nil || row.Status != dnsbl.Listed {
		t.Fatalf("check = %+v err=%v", row, err)
	}
}

func TestAQueryZoneIsLookedUpAndThePublicZoneReadsTheAnswer(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	uribl, err := model.Query[models.Blocklist]().WhereEq("zone", "multi.uribl.com").WhereEq("kind", "domain").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &uribl, db.Values{"query_zone": "paid.uribl.test"}); err != nil {
		t.Fatal(err)
	}
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	paid, err := dnsbl.Host("domain", "paid.uribl.test", domain.Domain)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		paid: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}).AssertSucceeded()

	client.ActingAs(&user).Get("/monitored-domains/"+itoa(domain.ID)).AssertOK().
		AssertProp("checks.2.blocklist.zone", "multi.uribl.com").
		AssertProp("checks.2.status", "listed").
		AssertProp("checks.2.note", "black").
		AssertPropMissing("checks.2.blocklist.query_zone")
}

func TestTheMonitorDelistLinkUsesTheStoredURL(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.91", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
		AssertProp("checks.0.blocklist.zone", "zen.spamhaus.org").
		AssertProp("checks.0.blocklist.delist_url", spamhausDelist).
		AssertProp("listings.0.zone", "zen.spamhaus.org").
		AssertProp("listings.0.delist_url", spamhausDelist)
}

func TestAnAdminCanEditAndDeleteABlockList(t *testing.T) {
	client := tests.New(t)
	admin, team := member(client, true)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.92", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ipv4", "zen.spamhaus.org", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()

	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID)+"/edit", url.Values{
		"name":        {"PSBL renamed"},
		"kind":        {"ipv4"},
		"zone":        {"psbl.surriel.com"},
		"test_target": {"127.0.0.2"},
		"query_zone":  {"paid.psbl.surriel.com"},
		"delist_url":  {"https://psbl.org/remove?ip={target}"},
	}).AssertRedirect("/admin/blocklists")
	stored, err := model.Find[models.Blocklist](client.Context(), psbl.ID)
	if err != nil || stored.Name != "PSBL renamed" || stored.QueryZone == nil || stored.QueryZone.Value != "paid.psbl.surriel.com" {
		t.Fatalf("edited = %+v err=%v", stored, err)
	}
	if stored.DelistURL == nil || *stored.DelistURL != "https://psbl.org/remove?ip={target}" {
		t.Fatalf("delist = %v", stored.DelistURL)
	}
	client.ActingAs(&admin).Get("/admin/blocklists").AssertOK().
		AssertSee("●●●●.psbl.surriel.com").
		AssertDontSee("paid.psbl.surriel.com").
		AssertDontSee("Uses a query zone").
		AssertInertia("Admin/Blocklists")
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID)+"/edit", url.Values{
		"name":        {"PSBL renamed"},
		"kind":        {"ipv4"},
		"zone":        {"psbl.surriel.com"},
		"test_target": {"127.0.0.2"},
		"delist_url":  {"https://psbl.org/remove?ip={target}"},
	}).AssertRedirect("/admin/blocklists")
	kept, err := model.Find[models.Blocklist](client.Context(), psbl.ID)
	if err != nil || kept.QueryZone == nil || kept.QueryZone.Value != "paid.psbl.surriel.com" {
		t.Fatalf("blank edit = %+v err=%v", kept, err)
	}
	client.From("/admin/blocklists").ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID)+"/edit", url.Values{
		"name":        {"PSBL renamed"},
		"kind":        {"ipv4"},
		"zone":        {"psbl.surriel.com"},
		"test_target": {"127.0.0.2"},
		"query_zone":  {"not a zone"},
	}).AssertInvalidIn("edit-"+itoa(psbl.ID), "query_zone").
		AssertSessionMissingInput("query_zone")
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID)+"/edit", url.Values{
		"name":             {"PSBL renamed"},
		"kind":             {"ipv4"},
		"zone":             {"psbl.surriel.com"},
		"test_target":      {"127.0.0.2"},
		"clear_query_zone": {"on"},
		"delist_url":       {""},
	}).AssertRedirect("/admin/blocklists")
	stored, err = model.Find[models.Blocklist](client.Context(), psbl.ID)
	if err != nil || stored.QueryZone != nil || stored.DelistURL != nil {
		t.Fatalf("cleared = %+v err=%v", stored, err)
	}

	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Delete("/admin/blocklists/" + itoa(zen.ID)).AssertRedirect("/admin/blocklists")
	if _, err := model.Find[models.Blocklist](client.Context(), zen.ID); err == nil {
		t.Fatal("zen still exists")
	}
	left, err := model.Query[models.BlocklistCheck]().WhereEq("blocklist_id", zen.ID).Count(client.Context())
	if err != nil || left != 0 {
		t.Fatalf("zen checks = %d err=%v", left, err)
	}
	cleared, err := model.Find[models.MonitoredIP](client.Context(), ip.ID)
	if err != nil || cleared.LastStatus != dnsbl.Clean {
		t.Fatalf("last status = %s err=%v", cleared.LastStatus, err)
	}
	client.ActingAs(&admin).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
		AssertProp("listings", []any{})
}

func TestADuplicateZoneAndKindIsRejected(t *testing.T) {
	client := tests.New(t)
	admin, _ := member(client, true)
	client.ActingAs(&admin).Post("/admin/blocklists", url.Values{
		"name":        {"Again"},
		"kind":        {"ipv4"},
		"zone":        {"zen.spamhaus.org"},
		"test_target": {"127.0.0.2"},
	}).AssertInvalidIn("create", "zone")
	client.ActingAs(&admin).Post("/admin/blocklists", url.Values{
		"name":        {"Bad"},
		"kind":        {"ipv4"},
		"zone":        {"bl.bad.test"},
		"test_target": {"127.0.0.2"},
		"delist_url":  {"javascript:alert(1)"},
		"query_zone":  {"not a zone"},
	}).AssertInvalidIn("create", "delist_url", "query_zone")

	spamcop, err := model.Query[models.Blocklist]().WhereEq("zone", "bl.spamcop.net").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(spamcop.ID)+"/edit", url.Values{
		"name":        {"SpamCop"},
		"kind":        {"ipv4"},
		"zone":        {"zen.spamhaus.org"},
		"test_target": {"127.0.0.2"},
	}).AssertInvalidIn("edit-"+itoa(spamcop.ID), "zone")
}

func TestARegularUserCannotChangeTheCatalog(t *testing.T) {
	client := tests.New(t)
	user, _ := member(client, false)
	list, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	fields := url.Values{"name": {"Nope"}, "kind": {"ipv4"}, "zone": {"bl.nope.test"}, "test_target": {"127.0.0.2"}}
	client.ActingAs(&user).Post("/admin/blocklists", fields).AssertForbidden()
	client.ActingAs(&user).Post("/admin/blocklists/"+itoa(list.ID)+"/edit", fields).AssertForbidden()
	client.ActingAs(&user).Delete("/admin/blocklists/" + itoa(list.ID)).AssertForbidden()
	client.Post("/admin/blocklists", fields).AssertRedirect("/login")
}

func TestExportFailsWhenTheDestinationIsNotAFile(t *testing.T) {
	client := tests.New(t)

	client.CommandArgs([]string{"blocklists:export", t.TempDir()}).AssertFailed()
}

func TestExportWritesTheCatalogInIDOrder(t *testing.T) {
	client := tests.New(t)
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &zen, db.Values{
		"name":       "Renamed ZEN",
		"query_zone": "paid.zen.example",
	}); err != nil {
		t.Fatal(err)
	}
	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &psbl, db.Values{"enabled": false}); err != nil {
		t.Fatal(err)
	}
	extra := models.Blocklist{Name: "ZZ Export", Zone: "zz.export.test", Kind: "ipv4", Enabled: true}
	if err := model.Create(client.Context(), &extra); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "blocklists.go")
	client.CommandArgs([]string{"blocklists:export", path}).AssertSuccessful().AssertErrorOutputContains("Wrote")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	for _, piece := range []string{"Renamed ZEN", spamhausDelist, "Enabled: false", "ZZ Export"} {
		if !strings.Contains(text, piece) {
			t.Fatalf("export missing %q", piece)
		}
	}
	if strings.Contains(text, "paid.zen.example") {
		t.Fatal("export wrote the query zone")
	}
	renamed := strings.Index(text, "Renamed ZEN")
	spamcop := strings.Index(text, "SpamCop")
	dbl := strings.Index(text, "Spamhaus DBL")
	hostkarma := strings.Index(text, "hostkarma.junkemailfilter.com")
	added := strings.Index(text, "zz.export.test")
	if renamed < 0 || spamcop < renamed || dbl < spamcop || hostkarma < dbl || added < hostkarma {
		t.Fatalf("order renamed=%d spamcop=%d dbl=%d hostkarma=%d added=%d", renamed, spamcop, dbl, hostkarma, added)
	}
}

func TestASavedQueryZoneStaysOffTheAdminAndMonitorPages(t *testing.T) {
	client := tests.New(t)
	admin, team := member(client, true)
	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &psbl, db.Values{"query_zone": "paid.psbl.surriel.com"}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/admin/blocklists").AssertOK().AssertInertia("Admin/Blocklists").
		AssertSee("●●●●.psbl.surriel.com").
		AssertDontSee("paid.psbl.surriel.com").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Each("ipv4", func(list *webtest.JSON) { list.Missing("query_zone").Etc() }).
				Each("ipv6", func(list *webtest.JSON) { list.Missing("query_zone").Etc() }).
				Each("domains", func(list *webtest.JSON) { list.Missing("query_zone").Etc() })
		})

	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.93", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	host, err := dnsbl.Host("ipv4", "paid.psbl.surriel.com", ip.Address)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckBlocklists{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.ActingAs(&admin).Get("/monitored-ips/" + itoa(ip.ID)).AssertOK().
		AssertDontSee("paid.psbl.surriel.com").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Each("checks", func(check *webtest.JSON) {
				check.Scope("blocklist", func(list *webtest.JSON) { list.Missing("query_zone").Etc() }).Etc()
			})
		})
}

func TestTheSeparateSpamRATSListsAreDroppedWhenUnused(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.40", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}

	unused := models.Blocklist{Name: "SpamRATS Spam", Zone: "spam.spamrats.com", Kind: "ipv4"}
	enabled := models.Blocklist{Name: "SpamRATS Dyna", Zone: "dyna.spamrats.com", Kind: "ipv4", Enabled: true}
	keyed := models.Blocklist{Name: "SpamRATS NoPtr", Zone: "noptr.spamrats.com", Kind: "ipv4"}
	for _, list := range []*models.Blocklist{&unused, &enabled, &keyed} {
		if err := model.Create(client.Context(), list); err != nil {
			t.Fatal(err)
		}
	}
	if err := model.Update(client.Context(), &keyed, db.Values{"query_zone": "paid.noptr.spamrats.com"}); err != nil {
		t.Fatal(err)
	}
	check := models.BlocklistCheck{
		BlocklistID: unused.ID,
		TargetType:  ip.MorphName(),
		TargetID:    ip.ID,
		Status:      "error",
		CheckedAt:   date.Now(client.Context()),
	}
	if err := model.Create(client.Context(), &check); err != nil {
		t.Fatal(err)
	}

	if err := migrations.DropSeparateSpamRATSLists(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("blocklists", db.Values{"id": unused.ID})
	client.AssertDatabaseMissing("blocklist_checks", db.Values{"id": check.ID})
	client.AssertDatabaseHas("blocklists", db.Values{"id": enabled.ID, "zone": "dyna.spamrats.com"})
	client.AssertDatabaseHas("blocklists", db.Values{"id": keyed.ID, "zone": "noptr.spamrats.com"})
	client.AssertDatabaseHas("blocklists", db.Values{"zone": "all.spamrats.com", "kind": "ipv4"})
}

func TestPlainQueryZonesAreSealed(t *testing.T) {
	client := tests.New(t)
	plain, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	blank, err := model.Query[models.Blocklist]().WhereEq("zone", "bl.spamcop.net").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("blocklists").WhereEq("id", plain.ID).Update(client.Context(), db.Values{"query_zone": "paid.psbl.surriel.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("blocklists").WhereEq("id", blank.ID).Update(client.Context(), db.Values{"query_zone": "  "}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &sealed, db.Values{"query_zone": "paid.zen.spamhaus.org"}); err != nil {
		t.Fatal(err)
	}

	if err := migrations.EncryptBlocklistQueryZones(client.Context()); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[models.Blocklist]().WhereEq("id", plain.ID).First(client.Context())
	if err != nil || stored.QueryZone == nil || stored.QueryZone.Value != "paid.psbl.surriel.com" {
		t.Fatalf("plain zone = %#v err=%v", stored.QueryZone, err)
	}
	cleared, err := model.Query[models.Blocklist]().WhereEq("id", blank.ID).First(client.Context())
	if err != nil || cleared.QueryZone != nil {
		t.Fatalf("blank zone = %#v err=%v", cleared.QueryZone, err)
	}
	kept, err := model.Query[models.Blocklist]().WhereEq("id", sealed.ID).First(client.Context())
	if err != nil || kept.QueryZone == nil || kept.QueryZone.Value != "paid.zen.spamhaus.org" {
		t.Fatalf("sealed zone = %#v err=%v", kept.QueryZone, err)
	}
}
