package feature_test

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"strings"
	"testing"
	"time"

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

func TestInboundWebhookEnqueuesFCrDNSForPrivateIP(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "priv-fc@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	queued := queuetest.New(client)
	body := map[string]any{
		"timestamp":  "2026-12-05T12:00:00Z",
		"from":       []map[string]string{{"Address": "sender@example.com"}},
		"to":         []map[string]string{{"Address": "priv-fc@seed.test"}},
		"subject":    "Private FCrDNS",
		"message_id": "<priv-fc@example.com>",
		"authentication_results": map[string]any{
			"spf": map[string]any{"result": "pass", "ip_address": "10.0.0.42"},
		},
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	queued.AssertPushed[jobs.CheckSeedSendingFCrDNS]()
}

func TestInboundWebhookSkipsFCrDNSEnqueueWhenUnknown(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "no-ip@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	queued := queuetest.New(client)
	body := map[string]any{
		"timestamp":  "2026-12-05T12:00:00Z",
		"from":       []map[string]string{{"Address": "sender@example.com"}},
		"to":         []map[string]string{{"Address": "no-ip@seed.test"}},
		"subject":    "No IP",
		"message_id": "<no-ip@example.com>",
		"authentication_results": map[string]any{
			"spf": map[string]any{"result": "pass"},
		},
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	queued.AssertNotPushed[jobs.CheckSeedSendingFCrDNS]()
}

func TestInboundWebhookSkipsFCrDNSEnqueueWhenAlreadyStored(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "stored-fc@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	now := date.Now(client.Context())
	diag := actions.BuildSeedDiagnostics("a@example.com", "", "")
	actions.AttachSeedSendingIP(&diag, map[string]any{"spf": map[string]any{"ip_address": "93.184.216.20"}})
	diag.SendingIP.FCrDNS = seedSendingStoredFCrDNS(t, "93.184.216.20", dnsbl.FCrDNSResult{
		Status: dnsbl.FCrDNSForwardConfirmed, Confirmed: "mail.example.com",
	}, now)
	encoded := db.NewJSON(diag)
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<stored-fc@example.com>",
		FromAddress: "a@example.com", Subject: "Stored", ReceivedAt: now,
		Headers:               db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{"spf": map[string]any{"ip_address": "93.184.216.20"}}),
		Diagnostics:           &encoded,
		Status:                "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	queued := queuetest.New(client)
	body := map[string]any{
		"timestamp":  "2026-12-05T12:00:00Z",
		"from":       []map[string]string{{"Address": "sender@example.com"}},
		"to":         []map[string]string{{"Address": "stored-fc@seed.test"}},
		"subject":    "Stored",
		"message_id": "<stored-fc@example.com>",
		"authentication_results": map[string]any{
			"spf": map[string]any{"result": "pass", "ip_address": "93.184.216.20"},
		},
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	queued.AssertNotPushed[jobs.CheckSeedSendingFCrDNS]()
}

func TestSeedSendingIPFCrDNSJobPrivateIPSkipped(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	test := seedSendingTest(t, client, team.ID, "private-skip", "10.0.0.8")
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	reloaded, _ := model.Find[models.SeedTest](client.Context(), test.ID)
	fc := reloaded.Diagnostics.V.SendingIP.FCrDNS
	if fc == nil || fc.Result.Status != "skipped" {
		t.Fatalf("fcrdns %#v", fc)
	}
}

func TestInboundWebhookRetriesFCrDNSEnqueue(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "retry-fc@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	queued := queuetest.New(client)
	body := map[string]any{
		"timestamp":  "2026-12-05T12:00:00Z",
		"from":       []map[string]string{{"Address": "sender@example.com"}},
		"to":         []map[string]string{{"Address": "retry-fc@seed.test"}},
		"subject":    "Retry FCrDNS",
		"message_id": "<retry-fc@example.com>",
		"authentication_results": map[string]any{
			"spf": map[string]any{"result": "pass", "ip_address": "93.184.216.9"},
		},
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	test, err := model.Query[models.SeedTest]().WhereEq("message_id", "<retry-fc@example.com>").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	queued.AssertPushedTimes[jobs.CheckSeedSendingFCrDNS](1)

	test.Diagnostics.V.SendingIP.FCrDNS = nil
	if err := model.Save(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	queued.AssertPushedTimes[jobs.CheckSeedSendingFCrDNS](2)
}

func TestSeedSendingIPFCrDNSJobMissingTestFails(t *testing.T) {
	client := tests.New(t)
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: 999_999}).AssertFailed()
}

func TestSeedSendingIPWebhookStoresUnmappedIPv4(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "unmap@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	queued := queuetest.New(client)
	body := map[string]any{
		"timestamp":  "2026-12-05T12:00:00Z",
		"from":       []map[string]string{{"Address": "sender@example.com"}},
		"to":         []map[string]string{{"Address": "unmap@seed.test"}},
		"subject":    "Unmap",
		"message_id": "<unmap@example.com>",
		"authentication_results": map[string]any{
			"spf": map[string]any{"result": "pass", "ip_address": "::ffff:93.184.216.88"},
		},
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	queued.AssertPushed[jobs.CheckSeedSendingFCrDNS]()
	test, err := model.Query[models.SeedTest]().WhereEq("message_id", "<unmap@example.com>").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if test.Diagnostics.V.SendingIP.Address != "93.184.216.88" || test.Diagnostics.V.SendingIP.Family != "ipv4" {
		t.Fatalf("sending ip %#v", test.Diagnostics.V.SendingIP)
	}
}

func TestSeedSendingIPWebhookEnqueuesFCrDNSOnly(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "s5-webhook@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNSRecords = actions.SeedSendingRecordLookup{
		PTR: map[string]dnsbl.PTRAnswer{
			"93.184.216.8": {Names: []string{"mail.example.com"}},
		},
		A: map[string]dnsbl.AAnswer{
			"mail.example.com": {Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.8")}},
		},
	}
	queued := queuetest.New(client)

	body := map[string]any{
		"timestamp":  "2026-12-05T12:00:00Z",
		"from":       []map[string]string{{"Address": "sender@example.com"}},
		"to":         []map[string]string{{"Address": "s5-webhook@seed.test"}},
		"subject":    "S5 webhook",
		"message_id": "<s5-webhook@example.com>",
		"authentication_results": map[string]any{
			"spf": map[string]any{"result": "pass", "ip_address": "93.184.216.8"},
		},
	}
	webhook(client).PostJSON("/api/webhooks/inbound-parse", body).AssertNoContent()
	queued.AssertPushed[jobs.CheckSeedSendingFCrDNS]()
	test, err := model.Query[models.SeedTest]().WhereEq("message_id", "<s5-webhook@example.com>").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if test.Diagnostics == nil || test.Diagnostics.V.SendingIP == nil || test.Diagnostics.V.SendingIP.Address != "93.184.216.8" {
		t.Fatalf("sending ip %#v", test.Diagnostics)
	}
}

func TestSeedSendingIPFCrDNSJobStatuses(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)

	lookup := actions.SeedSendingRecordLookup{
		PTR: map[string]dnsbl.PTRAnswer{
			"93.184.216.1":       {Names: []string{"ok.example.com"}},
			"93.184.216.2":       {},
			"93.184.216.3":       {Names: []string{"bad.example.com"}},
			"10.0.0.1":           {Names: []string{"ignored.example.com"}},
			"2620:0:862:ed1a::1": {Names: []string{"mail6.example.com"}},
		},
		A: map[string]dnsbl.AAnswer{
			"ok.example.com":  {Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.1")}},
			"bad.example.com": {Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.99")}},
		},
		AAAA: map[string]dnsbl.AAAAAnswer{
			"mail6.example.com": {Addrs: []netip.Addr{netip.MustParseAddr("2620:0:862:ed1a::1")}},
		},
	}
	services.From(client.Context()).DNSRecords = lookup

	cases := []struct {
		subject string
		ip      string
		want    string
	}{
		{"confirmed", "93.184.216.1", "forward_confirmed"},
		{"missing", "93.184.216.2", "missing"},
		{"mismatch", "93.184.216.3", "mismatch"},
		{"skipped", "10.0.0.1", "skipped"},
		{"ipv6", "2620:0:862:ed1a::1", "forward_confirmed"},
	}
	for _, tc := range cases {
		test := seedSendingTest(t, client, team.ID, tc.subject, tc.ip)
		client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
		reloaded, err := model.Find[models.SeedTest](client.Context(), test.ID)
		if err != nil {
			t.Fatal(err)
		}
		got := reloaded.Diagnostics.V.SendingIP.FCrDNS.Result.Status
		if got != tc.want {
			t.Fatalf("%s status = %q want %q", tc.subject, got, tc.want)
		}
	}
}

func TestSeedSendingIPFCrDNSJobPTRTimeout(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	ip := "93.184.216.77"
	services.From(client.Context()).DNSRecords = actions.SeedSendingRecordLookup{
		PTR: map[string]dnsbl.PTRAnswer{
			ip: actions.SeedSendingPTRTimeout(nil),
		},
	}
	test := seedSendingTest(t, client, team.ID, "timeout", ip)
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	reloaded, _ := model.Find[models.SeedTest](client.Context(), test.ID)
	if reloaded.Diagnostics.V.SendingIP.FCrDNS.Result.Status != "error" {
		t.Fatalf("status = %q", reloaded.Diagnostics.V.SendingIP.FCrDNS.Result.Status)
	}
}

func TestSeedSendingIPFCrDNSJobIdempotent(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	services.From(client.Context()).DNSRecords = actions.SeedSendingRecordLookup{
		PTR: map[string]dnsbl.PTRAnswer{"93.184.216.1": {Names: []string{"ok.example.com"}}},
		A:   map[string]dnsbl.AAnswer{"ok.example.com": {Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.1")}}},
	}
	test := seedSendingTest(t, client, team.ID, "idem", "93.184.216.1")
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	first, _ := model.Find[models.SeedTest](client.Context(), test.ID)
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	second, _ := model.Find[models.SeedTest](client.Context(), test.ID)
	if second.Diagnostics.V.SendingIP.FCrDNS.Result.Confirmed != first.Diagnostics.V.SendingIP.FCrDNS.Result.Confirmed {
		t.Fatal("confirmed ptr changed on retry")
	}
	raw, _ := json.Marshal(second.Diagnostics.V)
	if count := strings.Count(string(raw), `"confirmed"`); count != 1 {
		t.Fatalf("duplicate storage: %s", raw)
	}
}

func TestSeedSendingIPFCrDNSJobCreatesDiagnosticsWhenMissing(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "nodiag@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<nodiag@example.com>",
		FromAddress: "a@example.com", Subject: "nodiag", ReceivedAt: date.Now(client.Context()),
		Headers:               db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{"spf": map[string]any{"ip_address": "93.184.216.1"}}),
		Status:                "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNSRecords = actions.SeedSendingRecordLookup{
		PTR: map[string]dnsbl.PTRAnswer{"93.184.216.1": {Names: []string{"ok.example.com"}}},
		A:   map[string]dnsbl.AAnswer{"ok.example.com": {Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.1")}}},
	}
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	reloaded, _ := model.Find[models.SeedTest](client.Context(), test.ID)
	if reloaded.Diagnostics == nil || reloaded.Diagnostics.V.SendingIP.FCrDNS.Result.Status != "forward_confirmed" {
		t.Fatalf("diagnostics %#v", reloaded.Diagnostics)
	}
}

func TestSeedSendingIPFCrDNSJobFromAuthOnlyDiagnostics(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	address := models.SeedAddress{TeamID: team.ID, Address: "legacy@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := actions.BuildSeedDiagnostics("a@example.com", "", "")
	encoded := db.NewJSON(diag)
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<legacy@example.com>",
		FromAddress: "a@example.com", Subject: "legacy", ReceivedAt: date.Now(client.Context()),
		Headers:               db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{"spf": map[string]any{"ip_address": "93.184.216.1"}}),
		Diagnostics:           &encoded,
		Status:                "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).DNSRecords = actions.SeedSendingRecordLookup{
		PTR: map[string]dnsbl.PTRAnswer{"93.184.216.1": {Names: []string{"ok.example.com"}}},
		A:   map[string]dnsbl.AAnswer{"ok.example.com": {Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.1")}}},
	}
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	reloaded, _ := model.Find[models.SeedTest](client.Context(), test.ID)
	if reloaded.Diagnostics.V.SendingIP == nil || reloaded.Diagnostics.V.SendingIP.FCrDNS == nil {
		t.Fatal("expected fcrdns persisted with sending ip from auth")
	}
}

func TestSeedSendingIPFCrDNSJobInvalidAddressNoOp(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	test := seedSendingTest(t, client, team.ID, "invalid", "93.184.216.1")
	test.Diagnostics.V.SendingIP = &models.SeedSendingIP{Address: "not-valid", Family: "ipv4"}
	if err := model.Save(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	reloaded, _ := model.Find[models.SeedTest](client.Context(), test.ID)
	if reloaded.Diagnostics.V.SendingIP.FCrDNS != nil {
		t.Fatal("expected no fcrdns for invalid stored address")
	}
}

func TestSeedSendingIPFCrDNSJobUnknownIPNoOp(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	test := seedSendingTest(t, client, team.ID, "unknown", "")
	test.Diagnostics.V.SendingIP = &models.SeedSendingIP{Address: "unknown"}
	if err := model.Save(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	reloaded, _ := model.Find[models.SeedTest](client.Context(), test.ID)
	if reloaded.Diagnostics.V.SendingIP.FCrDNS != nil {
		t.Fatal("expected no fcrdns for unknown ip")
	}
}

func TestSeedSendingIPFCrDNSTruncatedPTRNames(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	names := make([]string, 12)
	for i := range names {
		names[i] = fmt.Sprintf("ptr%d.example.com", i)
	}
	a := map[string]dnsbl.AAnswer{}
	for i := range names {
		a[names[i]] = dnsbl.AAnswer{Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.99")}}
	}
	lookup := actions.SeedSendingRecordLookup{
		PTR: map[string]dnsbl.PTRAnswer{"93.184.216.10": {Names: names}},
		A:   a,
	}
	services.From(client.Context()).DNSRecords = lookup
	test := seedSendingTest(t, client, team.ID, "trunc", "93.184.216.10")
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	reloaded, _ := model.Find[models.SeedTest](client.Context(), test.ID)
	fc := reloaded.Diagnostics.V.SendingIP.FCrDNS
	if fc.Result.Status != "partial_no_match" || !fc.Result.Truncated {
		t.Fatalf("fcrdns %#v", fc)
	}
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("sending_ip.fcrdns.status", "partial_no_match").
		AssertProp("sending_ip.fcrdns.label", "No match in the first 10 PTR names").
		AssertProp("sending_ip.fcrdns.partial_summary", "2 more names were not checked.")
}

func TestSeedSendingIPPageErrorPropsSanitized(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	diag := actions.BuildSeedDiagnostics("a@example.com", "", "")
	actions.AttachSeedSendingIP(&diag, map[string]any{"spf": map[string]any{"ip_address": "93.184.216.4"}})
	now := date.Now(client.Context())
	diag.SendingIP.FCrDNS = seedSendingStoredFCrDNS(t, "93.184.216.4", dnsbl.FCrDNSResult{
		Status: dnsbl.FCrDNSError, ErrReason: "timed out",
	}, now)
	address := models.SeedAddress{TeamID: team.ID, Address: "errpage@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	encoded := db.NewJSON(diag)
	test := models.SeedTest{
		TeamID: team.ID, SeedAddressID: address.ID, MessageID: "<errpage@example.com>",
		FromAddress: "a@example.com", Subject: "err page", ReceivedAt: now,
		Headers:               db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{"spf": map[string]any{"ip_address": "93.184.216.4"}}),
		Diagnostics:           &encoded,
		Status:                "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("sending_ip.fcrdns.retry_hint", "Send another seed test from this IP to check again.").
		AssertPropMissing("sending_ip.fcrdns.ErrReason").
		AssertDontSee("SERVFAIL")
}

func TestSeedSendingIPPageProps(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	services.From(client.Context()).DNSRecords = actions.SeedSendingRecordLookup{
		PTR: map[string]dnsbl.PTRAnswer{"93.184.216.1": {Names: []string{"ok.example.com"}}},
		A:   map[string]dnsbl.AAnswer{"ok.example.com": {Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.1")}}},
	}
	test := seedSendingTest(t, client, team.ID, "page", "93.184.216.1")
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("sending_ip.address", "93.184.216.1").
		AssertProp("sending_ip.family", "ipv4").
		AssertProp("sending_ip.fcrdns.status", "forward_confirmed").
		AssertProp("sending_ip.fcrdns.label", "Reverse DNS confirmed").
		AssertPropMissing("sending_ip.fcrdns.ErrReason")
}

func TestSeedSendingIPFCrDNSMappedPublicChecked(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	public := netip.MustParseAddr("93.184.216.38")
	mapped := netip.MustParseAddr("::ffff:93.184.216.38")
	services.From(client.Context()).DNSRecords = actions.SeedSendingRecordLookup{
		PTR: map[string]dnsbl.PTRAnswer{
			public.String(): {Names: []string{"mapped-mail.example.com"}},
		},
		A: map[string]dnsbl.AAnswer{
			"mapped-mail.example.com": {Addrs: []netip.Addr{public}},
		},
	}
	auth := map[string]any{"spf": map[string]any{"ip_address": mapped.String()}}
	diag := actions.BuildSeedDiagnostics("a@example.com", "", "")
	actions.AttachSeedSendingIP(&diag, auth)
	test := seedSendingTestWithDiag(t, client, team.ID, "mapped-pub", auth, diag)
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	reloaded, _ := model.Find[models.SeedTest](client.Context(), test.ID)
	fc := reloaded.Diagnostics.V.SendingIP.FCrDNS
	if fc == nil || fc.Result.Status != "forward_confirmed" {
		t.Fatalf("fcrdns %#v", fc)
	}
}

func TestSeedSendingIPFCrDNSMappedPrivateSkipped(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	test := seedSendingTest(t, client, team.ID, "mapped-priv", "::ffff:10.0.0.5")
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	reloaded, _ := model.Find[models.SeedTest](client.Context(), test.ID)
	fc := reloaded.Diagnostics.V.SendingIP.FCrDNS
	if fc == nil || fc.Result.Status != "skipped" || fc.Result.SkipKind != "private" {
		t.Fatalf("fcrdns %#v", fc)
	}
}

func TestSeedSendingIPFCrDNSIPv4TranslatedSkippedOnPage(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	translated := "::ffff:0:93.184.216.99"
	test := seedSendingTest(t, client, team.ID, "translated-v6", translated)
	client.Attempt(jobs.CheckSeedSendingFCrDNS{SeedTestID: test.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/seed-tests/"+itoa(test.ID)).AssertOK().
		AssertProp("sending_ip.fcrdns.status", "skipped").
		AssertProp("sending_ip.fcrdns.detail", "This address isn't a public sending IP.")
}

func seedSendingStoredFCrDNS(t *testing.T, addr string, got dnsbl.FCrDNSResult, when time.Time) *models.SeedSendingIPFCrDNS {
	t.Helper()
	parsed := netip.MustParseAddr(addr)
	return &models.SeedSendingIPFCrDNS{
		CheckedAt: when,
		Result:    models.IPReverseDNSResultFrom(parsed, got),
	}
}

func seedSendingTestWithDiag(t *testing.T, client *laraveltest.Client, teamID int64, subject string, auth map[string]any, diag models.SeedTestDiagnostics) models.SeedTest {
	t.Helper()
	address := models.SeedAddress{TeamID: teamID, Address: subject + "@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	d := db.NewJSON(diag)
	test := models.SeedTest{
		TeamID: teamID, SeedAddressID: address.ID, MessageID: "<" + subject + "@example.com>",
		FromAddress: "a@example.com", Subject: subject, ReceivedAt: date.Now(client.Context()),
		Headers:               db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(auth),
		Diagnostics:           &d,
		Status:                "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	return test
}

func seedSendingTest(t *testing.T, client *laraveltest.Client, teamID int64, subject, ip string) models.SeedTest {
	t.Helper()
	address := models.SeedAddress{TeamID: teamID, Address: subject + "@seed.test", Active: true}
	if err := model.Create(client.Context(), &address); err != nil {
		t.Fatal(err)
	}
	diag := actions.BuildSeedDiagnostics("a@example.com", "", "")
	actions.AttachSeedSendingIP(&diag, map[string]any{"spf": map[string]any{"ip_address": ip}})
	test := models.SeedTest{
		TeamID: teamID, SeedAddressID: address.ID, MessageID: "<" + subject + "@example.com>",
		FromAddress: "a@example.com", Subject: subject, ReceivedAt: date.Now(client.Context()),
		Headers:               db.NewJSON(map[string][]string{}),
		AuthenticationResults: db.NewJSON(map[string]any{"spf": map[string]any{"ip_address": ip}}),
		Diagnostics:           func() *db.JSON[models.SeedTestDiagnostics] { d := db.NewJSON(diag); return &d }(),
		Status:                "complete",
	}
	if err := model.Create(client.Context(), &test); err != nil {
		t.Fatal(err)
	}
	return test
}
