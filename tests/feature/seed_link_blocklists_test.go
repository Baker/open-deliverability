package feature_test

import (
	"context"
	"encoding/json"
	"net"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/dnsbl"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func TestSeedLinkBlocklistDedupesQueries(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	domainList := enableBlocklist(t, client, "dbl.spamhaus.org", "domain")
	enableBlocklist(t, client, "zen.spamhaus.org", "ipv4")
	disabledDomain := enableBlocklist(t, client, "multi.surbl.org", "domain")
	if err := model.Update(client.Context(), disabledDomain, db.Values{"enabled": false}); err != nil {
		t.Fatal(err)
	}

	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "link-bl@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := db.NewJSON(models.SeedTestDiagnostics{
		Version: 1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{
			{Host: "cdn.tracker.vendor.com", Count: 1},
			{Host: "img.tracker.vendor.com", Count: 1},
			{Host: "123.0.0.45", Count: 1, IsIP: true},
		}},
	})
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<dedupe@example.com>",
		FromAddress: "a@vendor.com", Subject: "Dedupe", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}

	var calls atomic.Int32
	services.From(client.Context()).DNS = countingDNS{
		count: &calls,
		hosts: buildCleanDNSHosts(t, client, domainList, "cdn.tracker.vendor.com", "img.tracker.vendor.com", "vendor.com", "123.0.0.45"),
	}

	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: test.ID}).AssertSucceeded()

	// vendor.com once, two hosts, one IP target on ipv4 list (single ZEN lookup per target)
	want := int32(4)
	if got := calls.Load(); got != want {
		t.Fatalf("dns lookups = %d want %d", got, want)
	}
	rows, err := model.Query[models.SeedLinkListing]().WhereEq("seed_test_id", test.ID).Count(client.Context())
	if err != nil || rows != 5 {
		t.Fatalf("stored rows = %d err=%v (cdn+img each host+org + IP)", rows, err)
	}
}

func TestSeedLinkBlocklistSharedOrgDomainEachHost(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	dbl := enableBlocklist(t, client, "dbl.spamhaus.org", "domain")

	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "shared-org@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := db.NewJSON(models.SeedTestDiagnostics{
		Version: 1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{
			{Host: "cdn.tracker.vendor.com", Count: 1},
			{Host: "img.tracker.vendor.com", Count: 1},
			{Host: "vendor.com", Count: 1},
		}},
	})
	listed := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<shared-listed@example.com>",
		FromAddress: "a@vendor.com", Subject: "Shared org listed", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(client.Context(), &listed); err != nil {
		t.Fatal(err)
	}

	hosts := map[string][]netip.Addr{}
	qOrg, _ := dnsbl.Host("domain", dbl.Zone, "vendor.com")
	hosts[qOrg] = []netip.Addr{netip.MustParseAddr("127.0.1.2")}
	for _, h := range []string{"cdn.tracker.vendor.com", "img.tracker.vendor.com", "vendor.com"} {
		q, err := dnsbl.Host("domain", dbl.Zone, h)
		if err != nil {
			t.Fatal(err)
		}
		if h == "vendor.com" {
			continue
		}
		hosts[q] = nil
	}
	var calls atomic.Int32
	services.From(client.Context()).DNS = countingDNS{count: &calls, hosts: hosts}

	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: listed.ID}).AssertSucceeded()
	wantDNS := int32(3) // cdn, img, and vendor.com (host; org equals host so one lookup)
	if got := calls.Load(); got != wantDNS {
		t.Fatalf("dns lookups = %d want %d", got, wantDNS)
	}

	listedPage := client.ActingAs(&user).Get("/seed-tests/" + itoa(listed.ID)).AssertOK()
	for i, host := range []string{"cdn.tracker.vendor.com", "img.tracker.vendor.com", "vendor.com"} {
		idx := strconv.Itoa(i)
		listedPage.AssertProp("link_blocklists.hosts."+idx+".host", host).
			AssertProp("link_blocklists.hosts."+idx+".status", "listed")
	}

	// Org-domain lookup error propagates to every host that shares it.
	diag2 := db.NewJSON(models.SeedTestDiagnostics{
		Version: 1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{
			{Host: "cdn.tracker.vendor.com", Count: 1},
			{Host: "img.tracker.vendor.com", Count: 1},
		}},
	})
	errTest := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<shared-err@example.com>",
		FromAddress: "a@vendor.com", Subject: "Shared org error", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag2, Status: "complete",
	}
	if err := model.Create(client.Context(), &errTest); err != nil {
		t.Fatal(err)
	}
	hosts2 := map[string][]netip.Addr{}
	for _, h := range []string{"cdn.tracker.vendor.com", "img.tracker.vendor.com", "vendor.com"} {
		q, err := dnsbl.Host("domain", dbl.Zone, h)
		if err != nil {
			t.Fatal(err)
		}
		if h == "vendor.com" {
			hosts2[q] = []netip.Addr{netip.MustParseAddr("127.0.1.255")}
		} else {
			hosts2[q] = nil
		}
	}
	services.From(client.Context()).DNS = countingDNS{count: &atomic.Int32{}, hosts: hosts2}
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: errTest.ID}).AssertSucceeded()
	errPage := client.ActingAs(&user).Get("/seed-tests/" + itoa(errTest.ID)).AssertOK()
	for i, host := range []string{"cdn.tracker.vendor.com", "img.tracker.vendor.com"} {
		idx := strconv.Itoa(i)
		errPage.AssertProp("link_blocklists.hosts."+idx+".host", host).
			AssertProp("link_blocklists.hosts."+idx+".status", "incomplete")
	}
}

func TestSeedLinkBlocklistNotCheckedWhenNoApplicableLists(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	_ = enableBlocklist(t, client, "multi.uribl.com", "domain")

	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "not-checked@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	ipDiag := db.NewJSON(models.SeedTestDiagnostics{
		Version: 1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{
			{Host: "203.0.113.10", Count: 1, IsIP: true},
		}},
	})
	ipTest := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<ip-no-ipv4@example.com>",
		FromAddress: "a@example.com", Subject: "IP no lists", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &ipDiag, Status: "complete",
	}
	if err := model.Create(client.Context(), &ipTest); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: ipTest.ID}).AssertSucceeded()

	client.ActingAs(&user).Get("/seed-tests/"+itoa(ipTest.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.status", "not_checked")

	disableAllBlocklists(t, client)
	domainDiag := db.NewJSON(models.SeedTestDiagnostics{
		Version:   1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{{Host: "solo.example", Count: 1}}},
	})
	domainTest := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<no-lists@example.com>",
		FromAddress: "a@example.com", Subject: "No lists", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &domainDiag, Status: "complete",
	}
	if err := model.Create(client.Context(), &domainTest); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: domainTest.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/seed-tests/"+itoa(domainTest.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.status", "not_checked")
}

func TestSeedLinkBlocklistNotCheckedIgnoresLaterEnabledLists(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	dbl := enableBlocklist(t, client, "dbl.spamhaus.org", "domain")

	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "scan-only-dbl@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := db.NewJSON(models.SeedTestDiagnostics{
		Version: 1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{
			{Host: "203.0.113.44", Count: 1, IsIP: true},
		}},
	})
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<dbl-only-ip@example.com>",
		FromAddress: "a@example.com", Subject: "DBL only scan", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = countingDNS{count: &atomic.Int32{}, hosts: map[string][]netip.Addr{}}
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: test.ID}).AssertSucceeded()

	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.status", "not_checked")

	_ = enableBlocklist(t, client, "zen.spamhaus.org", "ipv4")
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.status", "not_checked")
	_ = dbl
}

func TestSeedLinkBlocklistBroaderOnlyScanIgnoresCleanAndErrors(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	zen := enableBlocklist(t, client, "zen.spamhaus.org", "ipv4")
	uce2 := enableBlocklist(t, client, "dnsbl-2.uceprotect.net", "ipv4")

	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "broader-scan@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := db.NewJSON(models.SeedTestDiagnostics{
		Version: 1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{
			{Host: "203.0.113.88", Count: 1, IsIP: true},
		}},
	})
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<broader-only@example.com>",
		FromAddress: "a@example.com", Subject: "Broader only", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	hosts := map[string][]netip.Addr{}
	qZen, _ := dnsbl.Host("ipv4", zen.Zone, "203.0.113.88")
	hosts[qZen] = nil
	qUCE, _ := dnsbl.Host("ipv4", uce2.Zone, "203.0.113.88")
	hosts[qUCE] = []netip.Addr{netip.MustParseAddr("127.0.0.2")}
	services.From(client.Context()).DNS = countingDNS{count: &atomic.Int32{}, hosts: hosts}
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: test.ID}).AssertSucceeded()

	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.status", "listed_broader")
}

func TestSeedLinkBlocklistZenPBLOutcomes(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	zen := enableBlocklist(t, client, "zen.spamhaus.org", "ipv4")
	uce2 := enableBlocklist(t, client, "dnsbl-2.uceprotect.net", "ipv4")

	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "zen-pbl@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := db.NewJSON(models.SeedTestDiagnostics{
		Version: 1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{
			{Host: "203.0.113.41", Count: 1, IsIP: true},
			{Host: "203.0.113.42", Count: 1, IsIP: true},
			{Host: "203.0.113.43", Count: 1, IsIP: true},
			{Host: "203.0.113.44", Count: 1, IsIP: true},
			{Host: "203.0.113.45", Count: 1, IsIP: true},
			{Host: "203.0.113.46", Count: 1, IsIP: true},
			{Host: "203.0.113.47", Count: 1, IsIP: true},
			{Host: "203.0.113.48", Count: 1, IsIP: true},
		}},
	})
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<zen-pbl@example.com>",
		FromAddress: "a@example.com", Subject: "ZEN PBL", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	stub := map[string][]netip.Addr{}
	put := func(target, code string) {
		t.Helper()
		q, err := dnsbl.Host("ipv4", zen.Zone, target)
		if err != nil {
			t.Fatal(err)
		}
		stub[q] = []netip.Addr{netip.MustParseAddr(code)}
	}
	putMulti := func(target string, codes ...string) {
		t.Helper()
		q, err := dnsbl.Host("ipv4", zen.Zone, target)
		if err != nil {
			t.Fatal(err)
		}
		addrs := make([]netip.Addr, len(codes))
		for i, code := range codes {
			addrs[i] = netip.MustParseAddr(code)
		}
		stub[q] = addrs
	}
	put("203.0.113.41", "127.0.0.10")
	put("203.0.113.42", "127.0.0.11")
	put("203.0.113.43", "127.0.0.2")
	put("203.0.113.44", "127.0.0.4")
	putMulti("203.0.113.45", "127.0.0.2", "127.0.0.10")
	put("203.0.113.46", "127.0.0.10")
	put("203.0.113.47", "127.255.255.254")
	put("203.0.113.48", "127.0.0.8")
	qUCE, _ := dnsbl.Host("ipv4", uce2.Zone, "203.0.113.46")
	stub[qUCE] = []netip.Addr{netip.MustParseAddr("127.0.0.2")}
	var lookups atomic.Int32
	services.From(client.Context()).DNS = countingDNS{count: &lookups, hosts: stub}

	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: test.ID}).AssertSucceeded()

	assertZen := func(host, wantStatus, wantCode string) {
		t.Helper()
		row, err := model.Query[models.SeedLinkListing]().
			WhereEq("seed_test_id", test.ID).
			WhereEq("host", host).
			WhereEq("blocklist_id", zen.ID).
			First(client.Context())
		if err != nil {
			t.Fatalf("%s: %v", host, err)
		}
		if row.Status != wantStatus {
			t.Fatalf("%s status=%s want %s", host, row.Status, wantStatus)
		}
		if wantCode != "" && (row.ReturnCode == nil || *row.ReturnCode != wantCode) {
			t.Fatalf("%s code=%v want %s", host, row.ReturnCode, wantCode)
		}
	}
	assertZen("203.0.113.41", dnsbl.Clean, "127.0.0.10")
	assertZen("203.0.113.42", dnsbl.Clean, "127.0.0.11")
	assertZen("203.0.113.43", dnsbl.Listed, "127.0.0.2")
	assertZen("203.0.113.44", dnsbl.Listed, "127.0.0.4")
	assertZen("203.0.113.45", dnsbl.Listed, "127.0.0.2")
	if row, err := model.Query[models.SeedLinkListing]().
		WhereEq("seed_test_id", test.ID).
		WhereEq("host", "203.0.113.45").
		WhereEq("blocklist_id", zen.ID).
		First(client.Context()); err != nil {
		t.Fatal(err)
	} else if row.Note == nil || !strings.Contains(*row.Note, "zen:pbl") {
		t.Fatalf("combo note=%v", row.Note)
	}

	page := client.ActingAs(&user).Get("/seed-tests/" + itoa(test.ID)).AssertOK()
	const pblNote = "Policy list (residential or dynamic IP), not a spam listing. This doesn't affect links."
	page.AssertProp("link_blocklists.hosts.0.status", "clean").
		AssertProp("link_blocklists.hosts.0.policy_notes.0.message", pblNote)
	page.AssertProp("link_blocklists.hosts.2.status", "listed").
		AssertProp("link_blocklists.hosts.2.listings.0.meaning", "spam source (SBL/CSS)")
	page.AssertProp("link_blocklists.hosts.3.status", "listed").
		AssertProp("link_blocklists.hosts.3.listings.0.meaning", "compromised or exploited host (XBL)")
	page.AssertProp("link_blocklists.hosts.4.status", "listed").
		AssertProp("link_blocklists.hosts.4.policy_notes.0.message", pblNote)
	page.AssertProp("link_blocklists.hosts.5.status", "listed_broader")
	assertZen("203.0.113.47", dnsbl.Error, "127.255.255.254")
	if row, err := model.Query[models.SeedLinkListing]().
		WhereEq("seed_test_id", test.ID).
		WhereEq("host", "203.0.113.47").
		WhereEq("blocklist_id", zen.ID).
		First(client.Context()); err != nil {
		t.Fatal(err)
	} else if row.ErrorCategory == nil || *row.ErrorCategory != "refused_or_blocked" {
		t.Fatalf("refusal category=%v", row.ErrorCategory)
	}
	assertZen("203.0.113.48", dnsbl.Listed, "127.0.0.8")
	page.AssertProp("link_blocklists.hosts.7.status", "listed").
		AssertProp("link_blocklists.hosts.7.listings.0.return_code", "127.0.0.8")
}

func TestSeedLinkBlocklistZenUsesQueryZoneOnce(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	zen := enableBlocklist(t, client, "zen.spamhaus.org", "ipv4")
	privateZone := "dqs-key.zen.spamhaus.org"
	if err := model.Update(client.Context(), zen, db.Values{"query_zone": privateZone}); err != nil {
		t.Fatal(err)
	}
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "zen-qz@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := db.NewJSON(models.SeedTestDiagnostics{
		Version: 1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{
			{Host: "203.0.113.60", Count: 1, IsIP: true},
		}},
	})
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<zen-qz@example.com>",
		FromAddress: "a@example.com", Subject: "ZEN query zone", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	qPrivate, err := dnsbl.Host("ipv4", privateZone, "203.0.113.60")
	if err != nil {
		t.Fatal(err)
	}
	qPublic, err := dnsbl.Host("ipv4", zen.Zone, "203.0.113.60")
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	seen := map[string]int{}
	services.From(client.Context()).DNS = lookupSpyDNS{
		count: &calls,
		seen:  seen,
		hosts: map[string][]netip.Addr{
			qPrivate: {netip.MustParseAddr("127.0.0.2"), netip.MustParseAddr("127.0.0.10")},
		},
	}

	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: test.ID}).AssertSucceeded()

	if got := calls.Load(); got != 1 {
		t.Fatalf("dns lookups = %d want 1", got)
	}
	if seen[qPrivate] != 1 {
		t.Fatalf("private zone lookups = %d want 1 (%s)", seen[qPrivate], qPrivate)
	}
	if seen[qPublic] != 0 {
		t.Fatalf("public zone should not be queried: %s", qPublic)
	}
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.status", "listed").
		AssertProp("link_blocklists.hosts.0.policy_notes.0.message", "Policy list (residential or dynamic IP), not a spam listing. This doesn't affect links.")
}

func TestSeedLinkBlocklistJobStubResolverListings(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	zen := enableBlocklist(t, client, "zen.spamhaus.org", "ipv4")
	uce2 := enableBlocklist(t, client, "dnsbl-2.uceprotect.net", "ipv4")
	inval := enableBlocklist(t, client, "uri.invaluement.com", "domain")
	sem := enableBlocklist(t, client, "uribl.spameatingmonkey.net", "domain")
	fmb := enableBlocklist(t, client, "bl.fmb.la", "domain")
	dbl := enableBlocklist(t, client, "dbl.spamhaus.org", "domain")

	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "job-stub@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := db.NewJSON(models.SeedTestDiagnostics{
		Version: 1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{
			{Host: "203.0.113.31", Count: 1, IsIP: true},
			{Host: "203.0.113.32", Count: 1, IsIP: true},
			{Host: "stub-sem.example", Count: 1},
			{Host: "stub-inval.example", Count: 1},
			{Host: "stub-fmb.example", Count: 1},
			{Host: "stub-dbl-bad.example", Count: 1},
		}},
	})
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<job-stub@example.com>",
		FromAddress: "a@example.com", Subject: "Job stub", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	stub := map[string][]netip.Addr{}
	add := func(kind, zone, target, code string) {
		q, err := dnsbl.Host(kind, zone, target)
		if err != nil {
			t.Fatal(err)
		}
		if code != "" {
			stub[q] = []netip.Addr{netip.MustParseAddr(code)}
		}
	}
	add("ipv4", zen.Zone, "203.0.113.31", "127.0.0.4")
	add("ipv4", zen.Zone, "203.0.113.32", "127.0.0.3")
	add("ipv4", uce2.Zone, "203.0.113.31", "127.0.0.2")
	add("domain", sem.Zone, "stub-sem.example", "127.0.0.2")
	for _, list := range []*models.Blocklist{dbl, fmb, inval} {
		q, err := dnsbl.Host("domain", list.Zone, "stub-sem.example")
		if err != nil {
			t.Fatal(err)
		}
		stub[q] = nil
	}
	add("domain", inval.Zone, "stub-inval.example", "127.0.0.2")
	add("domain", fmb.Zone, "stub-fmb.example", "127.0.0.2")
	add("domain", dbl.Zone, "stub-dbl-bad.example", "127.0.1.99")
	services.From(client.Context()).DNS = countingDNS{count: &atomic.Int32{}, hosts: stub}
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: test.ID}).AssertSucceeded()

	byZone := map[string]int64{
		zen.Zone: zen.ID, uce2.Zone: uce2.ID, inval.Zone: inval.ID, sem.Zone: sem.ID, fmb.Zone: fmb.ID, dbl.Zone: dbl.ID,
	}
	assertListing := func(host, zone, wantStatus, wantCode string) {
		t.Helper()
		row, err := model.Query[models.SeedLinkListing]().
			WhereEq("seed_test_id", test.ID).
			WhereEq("host", host).
			WhereEq("blocklist_id", byZone[zone]).
			First(client.Context())
		if err != nil {
			t.Fatalf("%s %s: %v", host, zone, err)
		}
		if row.Status != wantStatus {
			t.Fatalf("%s %s status=%s want %s", host, zone, row.Status, wantStatus)
		}
		if wantCode != "" && (row.ReturnCode == nil || *row.ReturnCode != wantCode) {
			t.Fatalf("%s %s code=%v want %s", host, zone, row.ReturnCode, wantCode)
		}
	}
	assertListing("203.0.113.31", zen.Zone, dnsbl.Listed, "127.0.0.4")
	assertListing("203.0.113.32", zen.Zone, dnsbl.Listed, "127.0.0.3")
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.listings.0.meaning", "compromised or exploited host (XBL)").
		AssertProp("link_blocklists.hosts.1.listings.0.meaning", "spam source (SBL/CSS)")
	assertListing("203.0.113.31", uce2.Zone, dnsbl.Listed, "127.0.0.2")
	assertListing("stub-sem.example", sem.Zone, dnsbl.Listed, "127.0.0.2")
	assertListing("stub-inval.example", inval.Zone, dnsbl.Listed, "127.0.0.2")
	assertListing("stub-fmb.example", fmb.Zone, dnsbl.Listed, "127.0.0.2")
	assertListing("stub-dbl-bad.example", dbl.Zone, dnsbl.Error, "127.0.1.99")

	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.2.status", "listed").
		AssertProp("link_blocklists.hosts.2.listings.0.return_code", "127.0.0.2").
		AssertProp("link_blocklists.hosts.2.listings.0.meaning", "127.0.0.2")
}

func TestInboundWebhookRetriesLinkBlocklistEnqueue(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "retry-bl@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	queued := queuetest.New(client)
	body := map[string]any{
		"timestamp":  "2026-12-05T12:00:00Z",
		"from":       []map[string]string{{"Address": "sender@example.com"}},
		"to":         []map[string]string{{"Address": "retry-bl@seed.test"}},
		"subject":    "Retry BL",
		"message_id": "<retry-bl@example.com>",
		"text_body":  "https://links.example.com/x",
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	test, err := model.Query[models.SeedTest]().WhereEq("message_id", "<retry-bl@example.com>").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	queued.AssertPushedTimes[jobs.CheckSeedLinkBlocklists](1)

	test.LinkBlocklistScannedAt = nil
	if err := model.Save(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	queued.AssertPushedTimes[jobs.CheckSeedLinkBlocklists](2)
}

func TestSeedLinkBlocklistListedDecodingAndStatuses(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	uribl := enableBlocklist(t, client, "multi.uribl.com", "domain")
	dbl := enableBlocklist(t, client, "dbl.spamhaus.org", "domain")

	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "status@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}

	mkTest := func(subject string, hosts []models.SeedLinkHost) models.SeedTest {
		diag := db.NewJSON(models.SeedTestDiagnostics{Version: 1, LinkHosts: &models.SeedLinkHosts{Hosts: hosts}})
		test := models.SeedTest{
			TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<" + subject + "@example.com>",
			FromAddress: "a@example.com", Subject: subject, ReceivedAt: date.Now(client.Context()),
			Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
			Diagnostics: &diag, Status: "complete",
		}
		if err := model.Create(client.Context(), &test); err != nil {
			t.Fatal(err)
		}
		return test
	}

	listedHost := "listed.example.com"
	listed := mkTest("listed", []models.SeedLinkHost{{Host: listedHost, Count: 1}})
	clean := mkTest("clean", []models.SeedLinkHost{{Host: "clean.example.com", Count: 1}})
	incomplete := mkTest("incomplete", []models.SeedLinkHost{{Host: "mix.example.com", Count: 1}})
	allErr := mkTest("error", []models.SeedLinkHost{{Host: "down.example", Count: 1}})

	hosts := map[string][]netip.Addr{}
	for _, target := range []string{listedHost, "clean.example.com", "mix.example.com", "down.example"} {
		for _, list := range []*models.Blocklist{uribl, dbl} {
			q, err := dnsbl.Host("domain", list.Zone, target)
			if err != nil {
				t.Fatal(err)
			}
			hosts[q] = nil
		}
	}
	qListed, _ := dnsbl.Host("domain", uribl.Zone, listedHost)
	hosts[qListed] = []netip.Addr{netip.MustParseAddr("127.0.0.2")}
	qURIBLError, _ := dnsbl.Host("domain", uribl.Zone, "mix.example.com")
	hosts[qURIBLError] = []netip.Addr{netip.MustParseAddr("127.0.0.1")}
	qMixDB, _ := dnsbl.Host("domain", dbl.Zone, "mix.example.com")
	hosts[qMixDB] = nil
	qDownURIBL, _ := dnsbl.Host("domain", uribl.Zone, "down.example")
	qDownDB, _ := dnsbl.Host("domain", dbl.Zone, "down.example")
	services.From(client.Context()).DNS = timeoutDNS{
		hosts:        hosts,
		timeoutHosts: map[string]struct{}{qMixDB: {}, qDownURIBL: {}, qDownDB: {}},
	}

	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: listed.ID}).AssertSucceeded()
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: clean.ID}).AssertSucceeded()
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: incomplete.ID}).AssertSucceeded()
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: allErr.ID}).AssertSucceeded()

	row, err := model.Query[models.SeedLinkListing]().
		WhereEq("seed_test_id", listed.ID).
		WhereEq("status", dnsbl.Listed).
		With("blocklist").
		First(client.Context())
	if err != nil || row.Note == nil || *row.Note != "black" {
		t.Fatalf("listed note = %#v err=%v", row.Note, err)
	}
	if row.Blocklist == nil || row.Blocklist.Zone != "multi.uribl.com" {
		t.Fatalf("list %#v", row.Blocklist)
	}

	listedBody := client.ActingAs(&user).Get("/seed-tests/"+itoa(listed.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.status", "listed").
		AssertProp("link_blocklists.hosts.0.listings.0.meaning", "blacklist").Body
	client.ActingAs(&user).Get("/seed-tests/"+itoa(clean.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.status", "clean")
	client.ActingAs(&user).Get("/seed-tests/"+itoa(incomplete.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.status", "incomplete")
	client.ActingAs(&user).Get("/seed-tests/"+itoa(allErr.ID)).AssertOK().
		AssertProp("link_blocklists.hosts.0.status", "error")

	uriblRow, err := model.Query[models.SeedLinkListing]().
		WhereEq("seed_test_id", incomplete.ID).
		WhereEq("blocklist_id", uribl.ID).
		WhereEq("status", dnsbl.Error).
		First(client.Context())
	if err != nil || uriblRow.ErrorCategory == nil || *uriblRow.ErrorCategory != "refused_or_blocked" {
		t.Fatalf("uribl blocked category = %#v err=%v", uriblRow.ErrorCategory, err)
	}

	forbidden := []string{"lookup failed", "paid.", "dqs", "query_zone", "secret-dqs", "i/o timeout"}
	assertNoSecretsInPage(t, listedBody, forbidden)
}

func TestInboundWebhookEnqueuesLinkBlocklistJobWithoutDNS(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "webhook-bl@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	services.From(client.Context()).DNS = countingDNS{count: &calls, hosts: map[string][]netip.Addr{}}
	queued := queuetest.New(client)

	body := map[string]any{
		"timestamp":  "2026-12-05T12:00:00Z",
		"from":       []map[string]string{{"Address": "sender@example.com"}},
		"to":         []map[string]string{{"Address": "webhook-bl@seed.test"}},
		"subject":    "Webhook BL",
		"message_id": "<webhook-bl@example.com>",
		"text_body":  "https://links.example.com/x",
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	if calls.Load() != 0 {
		t.Fatalf("webhook dns calls = %d", calls.Load())
	}
	test, err := model.Query[models.SeedTest]().WhereEq("message_id", "<webhook-bl@example.com>").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if test.LinkBlocklistScannedAt != nil {
		t.Fatal("webhook should not run the link blocklist job synchronously")
	}
	queued.AssertPushed[jobs.CheckSeedLinkBlocklists]()
}

func TestSeedLinkBlocklistJobRunsWithoutActiveInboxes(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	enableBlocklist(t, client, "dbl.spamhaus.org", "domain")
	inboxes, err := model.Query[models.SeedInbox]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for i := range inboxes {
		if err := model.Update(client.Context(), &inboxes[i], db.Values{"active": false}); err != nil {
			t.Fatal(err)
		}
	}
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "no-inbox@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := db.NewJSON(actions.BuildSeedDiagnostics("a@example.com", "https://solo.example.com/x", ""))
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<no-inbox@example.com>",
		FromAddress: "a@example.com", Subject: "No inbox", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{}}
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: test.ID}).AssertSucceeded()
	stored, err := model.Find[models.SeedTest](client.Context(), test.ID)
	if err != nil || stored.LinkBlocklistScannedAt == nil {
		t.Fatalf("scanned_at = %#v err=%v", stored.LinkBlocklistScannedAt, err)
	}
}

func TestSeedLinkBlocklistRetryIsIdempotent(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	list := enableBlocklist(t, client, "dbl.spamhaus.org", "domain")
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "retry@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := db.NewJSON(models.SeedTestDiagnostics{
		Version:   1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{{Host: "retry.example.com", Count: 1}}},
	})
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<retry@example.com>",
		FromAddress: "a@example.com", Subject: "Retry", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	q, _ := dnsbl.Host("domain", list.Zone, "retry.example.com")
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{q: {netip.MustParseAddr("127.0.0.2")}}}
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: test.ID}).AssertSucceeded()
	before, err := model.Query[models.SeedLinkListing]().WhereEq("seed_test_id", test.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: test.ID}).AssertSucceeded()
	after, err := model.Query[models.SeedLinkListing]().WhereEq("seed_test_id", test.ID).Count(client.Context())
	if err != nil || after != before {
		t.Fatalf("rows before=%d after=%d", before, after)
	}
}

func TestSeedLinkListingsCascadeOnDelete(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	enableBlocklist(t, client, "dbl.spamhaus.org", "domain")
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "cascade@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := db.NewJSON(models.SeedTestDiagnostics{
		Version:   1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{{Host: "gone.example.com", Count: 1}}},
	})
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<cascade@example.com>",
		FromAddress: "a@example.com", Subject: "Cascade", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{}}
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: test.ID}).AssertSucceeded()
	if err := model.Delete(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("seed_link_listings", 0)
}

func TestSeedLinkBlocklistPropsOmitPrivateZonesAndRawErrors(t *testing.T) {
	client := tests.New(t)
	disableAllBlocklists(t, client)
	psbl := enableBlocklist(t, client, "psbl.surriel.com", "ipv4")
	if err := model.Update(client.Context(), psbl, db.Values{"query_zone": "secret-dqs-key.psbl.surriel.com"}); err != nil {
		t.Fatal(err)
	}
	user, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "privacy@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := db.NewJSON(models.SeedTestDiagnostics{
		Version:   1,
		LinkHosts: &models.SeedLinkHosts{Hosts: []models.SeedLinkHost{{Host: "203.0.113.50", Count: 1, IsIP: true}}},
	})
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<privacy@example.com>",
		FromAddress: "a@example.com", Subject: "Privacy", ReceivedAt: date.Now(client.Context()),
		Headers: db.NewJSON(map[string][]string{}), AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: &diag, Status: "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	host, _ := dnsbl.Host("ipv4", "secret-dqs-key.psbl.surriel.com", "203.0.113.50")
	services.From(client.Context()).DNS = timeoutDNS{hosts: map[string][]netip.Addr{}, timeoutHosts: map[string]struct{}{host: {}}}
	client.Attempt(jobs.CheckSeedLinkBlocklists{SeedTestID: test.ID}).AssertSucceeded()

	body := client.ActingAs(&user).Get("/seed-tests/" + itoa(test.ID)).AssertOK().Body
	forbidden := []string{"secret-dqs-key", "query_zone", "lookup failed", "DNSError", "i/o timeout"}
	assertNoSecretsInPage(t, body, forbidden)
}

func disableAllBlocklists(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	lists, err := model.Query[models.Blocklist]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for i := range lists {
		if err := model.Update(client.Context(), &lists[i], db.Values{"enabled": false}); err != nil {
			t.Fatal(err)
		}
	}
}

func enableBlocklist(t *testing.T, client *laraveltest.Client, zone, kind string) *models.Blocklist {
	t.Helper()
	list, err := model.Query[models.Blocklist]().WhereEq("zone", zone).WhereEq("kind", kind).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &list, db.Values{"enabled": true}); err != nil {
		t.Fatal(err)
	}
	return &list
}

func buildCleanDNSHosts(t *testing.T, client *laraveltest.Client, domainList *models.Blocklist, targets ...string) map[string][]netip.Addr {
	t.Helper()
	hosts := map[string][]netip.Addr{}
	for _, target := range targets {
		kind := "domain"
		if net.ParseIP(target) != nil {
			kind = "ipv4"
		}
		var list models.Blocklist
		if kind == "domain" {
			list = *domainList
		} else {
			row, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			list = row
		}
		q, err := dnsbl.Host(kind, list.Zone, target)
		if err != nil {
			t.Fatal(err)
		}
		hosts[q] = nil
	}
	return hosts
}

type countingDNS struct {
	count *atomic.Int32
	hosts map[string][]netip.Addr
}

func (c countingDNS) Lookup(_ context.Context, host string) ([]netip.Addr, error) {
	c.count.Add(1)
	if addrs, ok := c.hosts[host]; ok {
		return addrs, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

type lookupSpyDNS struct {
	count *atomic.Int32
	seen  map[string]int
	hosts map[string][]netip.Addr
}

func (s lookupSpyDNS) Lookup(_ context.Context, host string) ([]netip.Addr, error) {
	s.count.Add(1)
	s.seen[host]++
	if addrs, ok := s.hosts[host]; ok {
		return addrs, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

type timeoutDNS struct {
	hosts        map[string][]netip.Addr
	timeoutHosts map[string]struct{}
}

func (t timeoutDNS) Lookup(_ context.Context, host string) ([]netip.Addr, error) {
	if _, ok := t.timeoutHosts[host]; ok {
		return nil, &net.DNSError{Err: "i/o timeout", IsTimeout: true}
	}
	if addrs, ok := t.hosts[host]; ok {
		return addrs, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

func assertNoSecretsInPage(t *testing.T, html string, forbidden []string) {
	t.Helper()
	match := regexp.MustCompile(`data-page="app"[^>]*>(.*?)</script>`).FindStringSubmatch(html)
	if match == nil {
		t.Fatal("missing inertia page JSON")
	}
	lower := strings.ToLower(match[1])
	for _, needle := range forbidden {
		if strings.Contains(lower, strings.ToLower(needle)) {
			t.Fatalf("page props contain forbidden %q", needle)
		}
	}
	_ = json.Valid([]byte(match[1]))
}
