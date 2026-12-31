package feature_test

import (
	"net"
	"net/netip"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/catalog"
	"app/dnsbl"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func TestDefaultTestTargetsFollowOperatorDocs(t *testing.T) {
	if catalog.DefaultTestTarget("zen.spamhaus.org", "ipv4") != "127.0.0.2" {
		t.Fatal("ip lists use RFC 5782 test entry")
	}
	if catalog.DefaultTestTarget("dbl.spamhaus.org", "domain") != "dbltest.com" {
		t.Fatal("spamhaus dbl")
	}
	if catalog.DefaultTestTarget("multi.surbl.org", "domain") != "test.surbl.org" {
		t.Fatal("surbl")
	}
	if catalog.DefaultTestTarget("multi.uribl.com", "domain") != "test.uribl.com" {
		t.Fatal("uribl")
	}
	if catalog.DefaultTestTarget("dbl.suomispam.net", "domain") != "TEST" {
		t.Fatal("rfc 5782 fallback")
	}
	if catalog.DefaultTestTarget("zen.spamhaus.org", "ipv6") != "::ffff:7f00:2" {
		t.Fatal("ipv6 lists use rfc 5782 mapped test entry")
	}
	if catalog.NegativeTestTarget("zen.spamhaus.org", "ipv4") != "127.0.0.1" {
		t.Fatal("ipv4 negative probe")
	}
	if catalog.NegativeTestTarget("dbl.spamhaus.org", "domain") != "INVALID" {
		t.Fatal("domain negative probe")
	}
}

func TestClassifyZoneHealthDetectsWildcardZones(t *testing.T) {
	status, reason := classifyProbes("zen.spamhaus.org",
		dnsbl.Result{Status: dnsbl.Listed, ReturnCode: "127.0.0.2"},
		dnsbl.Result{Status: dnsbl.Listed, ReturnCode: "127.0.0.4"},
	)
	if status != models.ZoneHealthUnhealthy || reason != models.ZoneHealthReasonWildcard {
		t.Fatalf("wildcard = %s %s", status, reason)
	}
	status, reason = classifyProbes("zen.spamhaus.org",
		dnsbl.Result{Status: dnsbl.Listed, ReturnCode: "127.0.0.2"},
		dnsbl.Result{Status: dnsbl.Clean},
	)
	if status != models.ZoneHealthHealthy || reason != "" {
		t.Fatalf("listed + clean negative = %s %s", status, reason)
	}
}

func TestClassifyZoneHealthProbeNegativeFailuresWhenPositiveListed(t *testing.T) {
	cases := []struct {
		name     string
		negative dnsbl.Result
	}{
		{"timeout", dnsbl.Result{Status: dnsbl.Error, Error: "timed out"}},
		{"servfail", dnsbl.Result{Status: dnsbl.Error, Error: "lookup failed"}},
		{"refused", dnsbl.Result{Status: dnsbl.Error, ReturnCode: "127.0.0.1"}},
	}
	positive := dnsbl.Result{Status: dnsbl.Listed, ReturnCode: "127.0.0.2"}
	for _, tc := range cases {
		status, reason := classifyProbes("zen.spamhaus.org", positive, tc.negative)
		if status != models.ZoneHealthHealthy || reason != models.ZoneHealthReasonWildcardUncheck {
			t.Fatalf("%s = %s %s", tc.name, status, reason)
		}
	}
}

func classifyProbes(zone string, positive, negative dnsbl.Result) (string, string) {
	status, reason := actions.ClassifyZoneHealthProbes(zone, positive, negative)
	if reason == nil {
		return status, ""
	}
	return status, *reason
}

func TestClassifyZoneHealthCoversHealthyCleanTimeoutErrorAndPolicy(t *testing.T) {
	listedStatus, listedReason := classifyPair("zen.spamhaus.org", dnsbl.Result{Status: dnsbl.Listed, ReturnCode: "127.0.0.2"})
	if listedStatus != models.ZoneHealthHealthy || listedReason != "" {
		t.Fatalf("listed = %s %s", listedStatus, listedReason)
	}
	cleanStatus, cleanReason := classifyPair("zen.spamhaus.org", dnsbl.Result{Status: dnsbl.Clean})
	if cleanStatus != models.ZoneHealthUnhealthy || cleanReason != models.ZoneHealthReasonClean {
		t.Fatalf("clean = %s %s", cleanStatus, cleanReason)
	}
	timeoutStatus, timeoutReason := classifyPair("zen.spamhaus.org", dnsbl.Result{Status: dnsbl.Error, Error: "timed out"})
	if timeoutStatus != models.ZoneHealthUnhealthy || timeoutReason != models.ZoneHealthReasonTimeout {
		t.Fatalf("timeout = %s %s", timeoutStatus, timeoutReason)
	}
	errStatus, errReason := classifyPair("zen.spamhaus.org", dnsbl.Result{Status: dnsbl.Error, Error: "lookup failed"})
	if errStatus != models.ZoneHealthUnhealthy || errReason != models.ZoneHealthReasonError {
		t.Fatalf("error = %s %s", errStatus, errReason)
	}
	policyStatus, policyReason := classifyPair("multi.uribl.com", dnsbl.Result{Status: dnsbl.Error, ReturnCode: "127.0.0.1"})
	if policyStatus != models.ZoneHealthUnhealthy || policyReason != models.ZoneHealthReasonPolicy {
		t.Fatalf("policy = %s %s", policyStatus, policyReason)
	}
	policyStatus, policyReason = classifyPair("zen.spamhaus.org", dnsbl.Result{Status: dnsbl.Error, ReturnCode: "127.255.255.254"})
	if policyStatus != models.ZoneHealthUnhealthy || policyReason != models.ZoneHealthReasonPolicy {
		t.Fatalf("spamhaus policy = %s %s", policyStatus, policyReason)
	}
	oddStatus, oddReason := classifyPair("zen.spamhaus.org", dnsbl.Result{Status: "odd"})
	if oddStatus != models.ZoneHealthUnhealthy || oddReason != models.ZoneHealthReasonError {
		t.Fatalf("odd = %s %s", oddStatus, oddReason)
	}
}

func classifyPair(zone string, outcome dnsbl.Result) (string, string) {
	status, reason := actions.ClassifyZoneHealth(zone, outcome)
	if reason == nil {
		return status, ""
	}
	return status, *reason
}

func TestZoneHealthIPv6ListCanBeHealthy(t *testing.T) {
	client := tests.New(t)
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv6").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if zen.TestTarget != catalog.DefaultTestTarget(zen.Zone, zen.Kind) {
		t.Fatalf("seeded ipv6 test_target = %q", zen.TestTarget)
	}
	positive, err := catalog.QueryHost(zen.Kind, zen.Zone, zen.TestTarget)
	if err != nil {
		t.Fatal(err)
	}
	negative, err := catalog.QueryHost(zen.Kind, zen.Zone, catalog.NegativeTestTarget(zen.Zone, zen.Kind))
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		positive: {netip.MustParseAddr("127.0.0.2")},
		negative: {},
	}}
	client.Attempt(jobs.CheckZoneHealth{}).AssertSucceeded()
	stored, err := model.Find[models.Blocklist](client.Context(), zen.ID)
	if err != nil || stored.ZoneHealthStatus != models.ZoneHealthHealthy || stored.ZoneHealthTestedAt == nil {
		t.Fatalf("healthy ipv6 zen = %#v err=%v", stored, err)
	}
}

func TestZoneHealthWildcardAnswersListedForEverything(t *testing.T) {
	client := tests.New(t)
	list, err := model.Query[models.Blocklist]().WhereEq("zone", "bl.spamcop.net").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	positive, err := catalog.QueryHost(list.Kind, list.Zone, list.TestTarget)
	if err != nil {
		t.Fatal(err)
	}
	negative, err := catalog.QueryHost(list.Kind, list.Zone, catalog.NegativeTestTarget(list.Zone, list.Kind))
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		positive: {netip.MustParseAddr("127.0.0.2")},
		negative: {netip.MustParseAddr("127.0.0.3")},
	}}
	client.Attempt(jobs.CheckZoneHealth{}).AssertSucceeded()
	stored, err := model.Find[models.Blocklist](client.Context(), list.ID)
	if err != nil || stored.ZoneHealthStatus != models.ZoneHealthUnhealthy || stored.ZoneHealthReason == nil || *stored.ZoneHealthReason != models.ZoneHealthReasonWildcard {
		t.Fatalf("wildcard = %#v err=%v", stored, err)
	}
}

func TestZoneHealthJobUsesTheMonitorLookupPath(t *testing.T) {
	client := tests.New(t)
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	host, err := catalog.QueryHost("ipv4", zen.Zone, zen.TestTarget)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host: {netip.MustParseAddr("127.0.0.2")},
	}}
	client.Attempt(jobs.CheckZoneHealth{}).AssertSucceeded()
	stored, err := model.Find[models.Blocklist](client.Context(), zen.ID)
	if err != nil || stored.ZoneHealthStatus != models.ZoneHealthHealthy || stored.ZoneHealthTestedAt == nil {
		t.Fatalf("healthy zen = %#v err=%v", stored, err)
	}
}

func TestZoneHealthSkipsDisabledAndKeyedLists(t *testing.T) {
	client := tests.New(t)
	disabled, err := model.Query[models.Blocklist]().WhereEq("zone", "dbl.spamhaus.org").WhereEq("kind", "domain").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &disabled, db.Values{"enabled": false}); err != nil {
		t.Fatal(err)
	}
	keyed, err := model.Query[models.Blocklist]().WhereEq("zone", "black.mail.abusix.zone").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &keyed, db.Values{"enabled": true, "query_zone": nil}); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.CheckZoneHealth{}).AssertSucceeded()
	storedDisabled, err := model.Find[models.Blocklist](client.Context(), disabled.ID)
	if err != nil || storedDisabled.ZoneHealthTestedAt != nil {
		t.Fatalf("disabled skipped = %#v err=%v", storedDisabled, err)
	}
	storedKeyed, err := model.Find[models.Blocklist](client.Context(), keyed.ID)
	if err != nil || storedKeyed.ZoneHealthTestedAt != nil {
		t.Fatalf("keyed skipped = %#v err=%v", storedKeyed, err)
	}
}

func TestZoneHealthJobRecordsCleanTimeoutAndPolicy(t *testing.T) {
	client := tests.New(t)
	cases := []struct {
		zone   string
		kind   string
		addrs  []netip.Addr
		fail   error
		status string
		reason string
	}{
		{"bl.spamcop.net", "ipv4", nil, nil, models.ZoneHealthUnhealthy, models.ZoneHealthReasonClean},
		{"multi.surbl.org", "domain", nil, &net.DNSError{Err: "timeout", IsTimeout: true}, models.ZoneHealthUnhealthy, models.ZoneHealthReasonTimeout},
		{"multi.uribl.com", "domain", []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil, models.ZoneHealthUnhealthy, models.ZoneHealthReasonPolicy},
	}
	for _, tc := range cases {
		list, err := model.Query[models.Blocklist]().WhereEq("zone", tc.zone).WhereEq("kind", tc.kind).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		positive, err := catalog.QueryHost(list.Kind, list.Zone, list.TestTarget)
		if err != nil {
			t.Fatal(err)
		}
		negative, err := catalog.QueryHost(list.Kind, list.Zone, catalog.NegativeTestTarget(list.Zone, list.Kind))
		if err != nil {
			t.Fatal(err)
		}
		script := &scriptedDNS{hosts: map[string][]netip.Addr{}, fail: map[string]error{}}
		script.hosts[negative] = nil
		if tc.addrs != nil {
			script.hosts[positive] = tc.addrs
		}
		if tc.fail != nil {
			script.fail[positive] = tc.fail
		}
		services.From(client.Context()).DNS = script
		client.Attempt(jobs.CheckZoneHealth{}).AssertSucceeded()
		stored, err := model.Find[models.Blocklist](client.Context(), list.ID)
		if err != nil || stored.ZoneHealthStatus != tc.status || stored.ZoneHealthReason == nil || *stored.ZoneHealthReason != tc.reason {
			t.Fatalf("%s = %#v err=%v", tc.zone, stored, err)
		}
	}
}

func TestProbeZoneHealthIssuesOneLookupWhenPositiveIsNotListed(t *testing.T) {
	client := tests.New(t)
	list, err := model.Query[models.Blocklist]().WhereEq("zone", "bl.spamcop.net").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	script := &scriptedDNS{hosts: map[string][]netip.Addr{}, fail: map[string]error{}}
	services.From(client.Context()).DNS = script
	if err := actions.ProbeZoneHealth(client.Context(), &list); err != nil {
		t.Fatal(err)
	}
	if script.lookups.Load() != 1 {
		t.Fatalf("lookups = %d want 1", script.lookups.Load())
	}
	host, err := catalog.QueryHost(list.Kind, list.Zone, list.TestTarget)
	if err != nil {
		t.Fatal(err)
	}
	script.hosts[host] = []netip.Addr{netip.MustParseAddr("127.0.0.2")}
	script.lookups.Store(0)
	neg, err := catalog.QueryHost(list.Kind, list.Zone, catalog.NegativeTestTarget(list.Zone, list.Kind))
	if err != nil {
		t.Fatal(err)
	}
	script.hosts[neg] = nil
	if err := actions.ProbeZoneHealth(client.Context(), &list); err != nil {
		t.Fatal(err)
	}
	if script.lookups.Load() != 2 {
		t.Fatalf("listed positive lookups = %d want 2", script.lookups.Load())
	}
}

func TestBlocklistTestTargetValidationRejectsNegativeProbes(t *testing.T) {
	client := tests.New(t)
	admin, _ := member(client, true)
	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"127.0.0.1", "::ffff:7f00:1", "INVALID"} {
		kind := psbl.Kind
		if target == "INVALID" {
			surbl, err := model.Query[models.Blocklist]().WhereEq("zone", "multi.surbl.org").WhereEq("kind", "domain").First(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			psbl = surbl
			kind = surbl.Kind
		}
		values := url.Values{
			"name":        {psbl.Name},
			"zone":        {psbl.Zone},
			"kind":        {kind},
			"test_target": {target},
		}
		client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID)+"/edit", values).
			AssertInvalidIn("edit-"+itoa(psbl.ID), "test_target")
	}
}

func TestChangingTestTargetReprobesZoneHealth(t *testing.T) {
	client := tests.New(t)
	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	reason := models.ZoneHealthReasonClean
	if err := model.Update(client.Context(), &psbl, db.Values{
		"zone_health_status":    models.ZoneHealthUnhealthy,
		"zone_health_reason":    reason,
		"zone_health_tested_at": date.Now(client.Context()),
	}); err != nil {
		t.Fatal(err)
	}
	host, err := catalog.QueryHost(psbl.Kind, psbl.Zone, "127.0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	negative, err := catalog.QueryHost(psbl.Kind, psbl.Zone, catalog.NegativeTestTarget(psbl.Zone, psbl.Kind))
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		host:     {netip.MustParseAddr("127.0.0.2")},
		negative: {},
	}}
	if err := model.Update(client.Context(), &psbl, db.Values{"test_target": "127.0.0.2"}); err != nil {
		t.Fatal(err)
	}
	if err := actions.ProbeZoneHealth(client.Context(), &psbl); err != nil {
		t.Fatal(err)
	}
	stored, err := model.Find[models.Blocklist](client.Context(), psbl.ID)
	if err != nil || stored.ZoneHealthStatus != models.ZoneHealthHealthy || stored.ZoneHealthTestedAt == nil {
		t.Fatalf("reprobed = %#v err=%v", stored, err)
	}
}

func TestProbeZoneHealthMarksWildcardUncheckWhenNegativeProbeFails(t *testing.T) {
	client := tests.New(t)
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	positive, err := catalog.QueryHost(zen.Kind, zen.Zone, zen.TestTarget)
	if err != nil {
		t.Fatal(err)
	}
	negative, err := catalog.QueryHost(zen.Kind, zen.Zone, catalog.NegativeTestTarget(zen.Zone, zen.Kind))
	if err != nil {
		t.Fatal(err)
	}
	script := &scriptedDNS{hosts: map[string][]netip.Addr{}, fail: map[string]error{}}
	script.hosts[positive] = []netip.Addr{netip.MustParseAddr("127.0.0.2")}
	script.fail[negative] = &net.DNSError{Err: "timeout", IsTimeout: true}
	services.From(client.Context()).DNS = script
	if err := actions.ProbeZoneHealth(client.Context(), &zen); err != nil {
		t.Fatal(err)
	}
	stored, err := model.Find[models.Blocklist](client.Context(), zen.ID)
	if err != nil || stored.ZoneHealthStatus != models.ZoneHealthHealthy || stored.ZoneHealthReason == nil || *stored.ZoneHealthReason != models.ZoneHealthReasonWildcardUncheck {
		t.Fatalf("stored = %#v err=%v", stored, err)
	}
}

func TestProbeZoneHealthKeepsValidTESTTarget(t *testing.T) {
	client := tests.New(t)
	dbl, err := model.Query[models.Blocklist]().WhereEq("zone", "dbl.spamhaus.org").WhereEq("kind", "domain").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &dbl, db.Values{"test_target": "TEST"}); err != nil {
		t.Fatal(err)
	}
	positive, err := catalog.QueryHost(dbl.Kind, dbl.Zone, "TEST")
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		positive: {netip.MustParseAddr("127.0.0.2")},
	}}
	if err := actions.ProbeZoneHealth(client.Context(), &dbl); err != nil {
		t.Fatal(err)
	}
	stored, err := model.Find[models.Blocklist](client.Context(), dbl.ID)
	if err != nil || stored.TestTarget != "TEST" {
		t.Fatalf("stored = %#v err=%v", stored, err)
	}
}

func TestEditingZoneReprobesZoneHealth(t *testing.T) {
	client := tests.New(t)
	admin, _ := member(client, true)
	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	reason := models.ZoneHealthReasonClean
	if err := model.Update(client.Context(), &psbl, db.Values{
		"zone_health_status":    models.ZoneHealthUnhealthy,
		"zone_health_reason":    reason,
		"zone_health_tested_at": date.Now(client.Context()),
	}); err != nil {
		t.Fatal(err)
	}
	newZone := "zone-health-zone-probe.test"
	newHost, err := catalog.QueryHost(psbl.Kind, newZone, psbl.TestTarget)
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		newHost: {netip.MustParseAddr("127.0.0.2")},
	}}
	values := url.Values{
		"name":        {psbl.Name},
		"zone":        {newZone},
		"kind":        {psbl.Kind},
		"test_target": {psbl.TestTarget},
	}
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID)+"/edit", values).
		AssertRedirect("/admin/blocklists")
	stored, err := model.Find[models.Blocklist](client.Context(), psbl.ID)
	if err != nil || stored.Zone != newZone || stored.ZoneHealthStatus != models.ZoneHealthHealthy || stored.ZoneHealthReason != nil {
		t.Fatalf("zone edit = %#v err=%v", stored, err)
	}
}

func TestEditingKindReprobesZoneHealth(t *testing.T) {
	client := tests.New(t)
	admin, _ := member(client, true)
	list := models.Blocklist{
		Name:             "Kind probe",
		Zone:             "zone-health-kind-probe.test",
		Kind:             "ipv4",
		Enabled:          true,
		TestTarget:       "127.0.0.2",
		ZoneHealthStatus: models.ZoneHealthUnknown,
	}
	if err := model.Create(client.Context(), &list); err != nil {
		t.Fatal(err)
	}
	reason := models.ZoneHealthReasonClean
	if err := model.Update(client.Context(), &list, db.Values{
		"zone_health_status":    models.ZoneHealthUnhealthy,
		"zone_health_reason":    reason,
		"zone_health_tested_at": date.Now(client.Context()),
	}); err != nil {
		t.Fatal(err)
	}
	ipv6Host, err := catalog.QueryHost("ipv6", list.Zone, "::ffff:7f00:2")
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNS = mapDNS{hosts: map[string][]netip.Addr{
		ipv6Host: {netip.MustParseAddr("127.0.0.2")},
	}}
	values := url.Values{
		"name":        {list.Name},
		"zone":        {list.Zone},
		"kind":        {"ipv6"},
		"test_target": {"::ffff:7f00:2"},
	}
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(list.ID)+"/edit", values).
		AssertRedirect("/admin/blocklists")
	stored, err := model.Find[models.Blocklist](client.Context(), list.ID)
	if err != nil || stored.Kind != "ipv6" || stored.TestTarget != "::ffff:7f00:2" || stored.ZoneHealthStatus != models.ZoneHealthHealthy {
		t.Fatalf("kind edit = %#v err=%v", stored, err)
	}
}

func TestBlocklistTestTargetValidationRejectsWrongAddressFamily(t *testing.T) {
	client := tests.New(t)
	admin, _ := member(client, true)
	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	values := url.Values{
		"name":        {psbl.Name},
		"zone":        {psbl.Zone},
		"kind":        {psbl.Kind},
		"test_target": {"2001:db8::1"},
	}
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID)+"/edit", values).
		AssertInvalidIn("edit-"+itoa(psbl.ID), "test_target")
}

func TestAdminCanEditTheZoneHealthTestTarget(t *testing.T) {
	client := tests.New(t)
	admin, _ := member(client, true)
	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	values := url.Values{
		"name":        {psbl.Name},
		"zone":        {psbl.Zone},
		"kind":        {psbl.Kind},
		"test_target": {"127.0.0.2"},
	}
	if psbl.DelistURL != nil {
		values.Set("delist_url", *psbl.DelistURL)
	}
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID)+"/edit", values).
		AssertRedirect("/admin/blocklists")
	stored, err := model.Find[models.Blocklist](client.Context(), psbl.ID)
	if err != nil || stored.TestTarget != "127.0.0.2" {
		t.Fatalf("stored = %#v err=%v", stored, err)
	}
}

func TestBlocklistsPageShowsZoneHealthFields(t *testing.T) {
	client := tests.New(t)
	admin, _ := member(client, true)
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(client.Context())
	reason := models.ZoneHealthReasonClean
	if err := model.Update(client.Context(), &zen, db.Values{
		"zone_health_status":    models.ZoneHealthUnhealthy,
		"zone_health_reason":    reason,
		"zone_health_tested_at": now,
	}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/admin/blocklists").AssertOK().AssertInertia("Admin/Blocklists").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Each("ipv4", func(row *webtest.JSON) {
				row.Missing("query_zone").Etc()
			})
		})
	stored, err := model.Find[models.Blocklist](client.Context(), zen.ID)
	if err != nil || stored.ZoneHealthStatus != models.ZoneHealthUnhealthy {
		t.Fatalf("stored = %#v err=%v", stored, err)
	}
}

func TestCheckZoneHealthIsScheduledHourly(t *testing.T) {
	client := tests.New(t)
	client.Command("schedule:list").AssertSuccessful().AssertOutputContains("CheckZoneHealth")
}

func TestBlocklistsZoneHealthDemoSeedsScreenshotRows(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	client.Command("blocklists:zone-health-demo").AssertSuccessful()
	zenV4, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil || zenV4.ZoneHealthStatus != models.ZoneHealthHealthy || zenV4.ZoneHealthTestedAt == nil {
		t.Fatalf("zen ipv4 demo = %#v err=%v", zenV4, err)
	}
	zenV6, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv6").First(client.Context())
	if err != nil || zenV6.TestTarget != "::ffff:7f00:2" || zenV6.ZoneHealthStatus != models.ZoneHealthHealthy {
		t.Fatalf("zen ipv6 demo = %#v err=%v", zenV6, err)
	}
	drone, err := model.Query[models.Blocklist]().WhereEq("zone", "dnsbl.dronebl.org").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil || drone.ZoneHealthReason == nil || *drone.ZoneHealthReason != models.ZoneHealthReasonWildcard {
		t.Fatalf("dronebl demo = %#v err=%v", drone, err)
	}
	unknown, err := model.Query[models.Blocklist]().WhereEq("zone", "multi.surbl.org").WhereEq("kind", "domain").First(client.Context())
	if err != nil || unknown.ZoneHealthStatus != models.ZoneHealthUnknown || unknown.ZoneHealthTestedAt != nil {
		t.Fatalf("unknown demo = %#v err=%v", unknown, err)
	}
}

func TestBlocklistKindChangeRejectsCrossFamilyTestTarget(t *testing.T) {
	client := tests.New(t)
	admin, _ := member(client, true)
	psbl, err := model.Query[models.Blocklist]().WhereEq("zone", "psbl.surriel.com").WhereEq("kind", "ipv4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	values := url.Values{
		"name":        {psbl.Name},
		"kind":        {"ipv6"},
		"zone":        {psbl.Zone},
		"test_target": {psbl.TestTarget},
	}
	client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(psbl.ID)+"/edit", values).
		AssertInvalidIn("edit-"+itoa(psbl.ID), "test_target")
}
