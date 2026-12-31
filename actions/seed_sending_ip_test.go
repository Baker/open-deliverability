package actions

import (
	"errors"
	"net/netip"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/dnsbl"
	"app/models"
)

func TestSendingIPFromAuth(t *testing.T) {
	addr, family, ok := sendingIPFromAuth(map[string]any{
		"spf": map[string]any{"result": "pass", "ip_address": "::ffff:192.0.2.1"},
	})
	if !ok || addr != "192.0.2.1" || family != "ipv4" {
		t.Fatalf("got %q %q ok=%v", addr, family, ok)
	}
	addr6, family6, ok6 := sendingIPFromAuth(map[string]any{
		"spf": map[string]any{"ip_address": "2001:db8::1"},
	})
	if !ok6 || addr6 != "2001:db8::1" || family6 != "ipv6" {
		t.Fatalf("ipv6 got %q %q ok=%v", addr6, family6, ok6)
	}
	if _, _, ok := sendingIPFromAuth(map[string]any{"spf": map[string]any{"result": "pass"}}); ok {
		t.Fatal("expected missing ip")
	}
	if _, _, ok := sendingIPFromAuth(map[string]any{"spf": map[string]any{"ip_address": "not-an-ip"}}); ok {
		t.Fatal("expected invalid ip")
	}
}

func TestRecordSeedSendingIPFromAuthNeverUsesReceivedHeader(t *testing.T) {
	ip := RecordSeedSendingIPFromAuth(map[string]any{
		"spf":      map[string]any{"result": "pass", "sender": "x@example.com"},
		"received": "from evil ([203.0.113.9])",
	})
	if ip.Address != seedSendingIPUnknown {
		t.Fatalf("address = %q", ip.Address)
	}
}

func TestSeedFCrDNSErrorMessageAllowlist(t *testing.T) {
	raw := seedFCrDNSErrorMessage(dnsbl.FCrDNSResult{
		Status:      dnsbl.FCrDNSError,
		FailedStage: "ptr",
		ErrReason:   "upstream resolver said SERVFAIL failure",
	})
	if raw != "server failure" {
		t.Fatalf("got %q", raw)
	}
	if got := seedFCrDNSErrorMessage(dnsbl.FCrDNSResult{
		Status:      dnsbl.FCrDNSError,
		FailedStage: "forward",
		Forwards: []dnsbl.FCrDNSForwardLookup{{
			Name:      "x.example.com",
			Outcome:   dnsbl.OutcomeTimeout,
			ErrReason: "i/o timeout",
		}},
	}); got != "timed out" {
		t.Fatalf("timeout got %q", got)
	}
	if got := seedFCrDNSErrorMessage(dnsbl.FCrDNSResult{
		Status:      dnsbl.FCrDNSError,
		FailedStage: "ptr",
		Err:         errors.New("secret resolver explosion at 10.0.0.1"),
		ErrReason:   "secret resolver explosion at 10.0.0.1",
	}); got != "DNS lookup failed." {
		t.Fatalf("sanitized got %q", got)
	}
	if got := seedFCrDNSErrorMessage(dnsbl.FCrDNSResult{
		Status:      dnsbl.FCrDNSError,
		FailedStage: "forward",
		Forwards: []dnsbl.FCrDNSForwardLookup{{
			Name:      "host.example.com",
			Outcome:   dnsbl.OutcomeError,
			ErrReason: "no such host",
		}},
	}); got != "DNS lookup failed." {
		t.Fatalf("forward error got %q", got)
	}
	if got := seedFCrDNSErrorMessage(dnsbl.FCrDNSResult{
		Status:      dnsbl.FCrDNSError,
		FailedStage: "forward",
	}); got != "DNS lookup failed." {
		t.Fatalf("fallback got %q", got)
	}
	if got := sanitizeRecordLookupFailure(errors.New("i/o timeout"), ""); got != "timed out" {
		t.Fatalf("err-only timeout got %q", got)
	}
}

func TestPresentSeedSendingIPStates(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	test := models.SeedTest{
		AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: "192.0.2.1",
					Family:  "ipv4",
					FCrDNS: &models.SeedSendingIPFCrDNS{
						Status:       "error",
						ErrorMessage: "DNS lookup failed.",
						CheckedAt:    when,
					},
				},
			})
			return &d
		}(),
	}
	got := PresentSeedSendingIP(&test)
	fc := got["fcrdns"].(map[string]any)
	if fc["label"] != "Couldn't check reverse DNS" {
		t.Fatalf("label %#v", fc["label"])
	}
	if fc["error_message"] != "DNS lookup failed." {
		t.Fatalf("error_message %#v", fc["error_message"])
	}
	if _, ok := fc["ErrReason"]; ok {
		t.Fatal("leaked resolver field")
	}
}

func TestPresentSeedSendingIPReadyDetails(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	test := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: "192.0.2.10",
					Family:  "ipv4",
					FCrDNS: &models.SeedSendingIPFCrDNS{
						Status: "mismatch", PTRNames: []string{"a.example.com"}, UncheckedPTR: 2,
						ErrorMessage: "", CheckedAt: when,
					},
				},
			})
			return &d
		}(),
	}
	got := PresentSeedSendingIP(&test)
	fc := got["fcrdns"].(map[string]any)
	if fc["unchecked_ptr"] != 2 {
		t.Fatalf("%#v", fc)
	}
	if fc["confirmed_ptr"] != nil {
		t.Fatalf("unexpected confirmed_ptr %#v", fc["confirmed_ptr"])
	}
}

func TestPresentSeedSendingIPConfirmedPTR(t *testing.T) {
	when := time.Now().UTC()
	test := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: "192.0.2.1",
					FCrDNS: &models.SeedSendingIPFCrDNS{
						Status: "forward_confirmed", ConfirmedPTR: "mail.example.com",
						PTRNames: []string{"mail.example.com"}, CheckedAt: when,
					},
				},
			})
			return &d
		}(),
	}
	fc := PresentSeedSendingIP(&test)["fcrdns"].(map[string]any)
	if fc["confirmed_ptr"] != "mail.example.com" {
		t.Fatalf("%#v", fc)
	}
}

func TestPresentSeedSendingIPAllFCrDNSLabels(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	statuses := []string{"forward_confirmed", "missing", "mismatch", "error", "skipped", "other"}
	for _, status := range statuses {
		test := models.SeedTest{
			Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
				d := db.NewJSON(models.SeedTestDiagnostics{
					Version: 1,
					SendingIP: &models.SeedSendingIP{
						Address: "192.0.2.1",
						Family:  "ipv4",
						FCrDNS:  &models.SeedSendingIPFCrDNS{Status: status, CheckedAt: when},
					},
				})
				return &d
			}(),
		}
		got := PresentSeedSendingIP(&test)
		fc := got["fcrdns"].(map[string]any)
		if fc["label"] == "" {
			t.Fatalf("status %q label empty", status)
		}
	}
}

func TestAttachSeedSendingIPNilDiag(t *testing.T) {
	AttachSeedSendingIP(nil, map[string]any{"spf": map[string]any{"ip_address": "192.0.2.1"}})
}

func TestAttachSeedSendingIPStoresAddress(t *testing.T) {
	diag := models.SeedTestDiagnostics{Version: 1}
	AttachSeedSendingIP(&diag, map[string]any{"spf": map[string]any{"ip_address": "192.0.2.44"}})
	if diag.SendingIP == nil || diag.SendingIP.Address != "192.0.2.44" {
		t.Fatalf("%#v", diag.SendingIP)
	}
}

func TestSeedFCrDNSExplanationCopy(t *testing.T) {
	if seedFCrDNSExplanation(string(dnsbl.FCrDNSMissing)) == "" {
		t.Fatal("missing explanation empty")
	}
	if seedFCrDNSExplanation(string(dnsbl.FCrDNSMismatch)) == "" {
		t.Fatal("mismatch explanation empty")
	}
}

func TestSeedSendingIPCGNAT(t *testing.T) {
	if !seedSendingIPCGNAT(netip.MustParseAddr("100.64.0.1")) {
		t.Fatal("expected CGNAT")
	}
	if seedSendingIPCGNAT(netip.MustParseAddr("2001:db8::1")) {
		t.Fatal("ipv6 not CGNAT")
	}
}

func TestShouldEnqueueSeedSendingFCrDNS(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	public := models.SeedTest{
		AuthenticationResults: db.NewJSON(map[string]any{"spf": map[string]any{"ip_address": "192.0.2.1"}}),
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version:   1,
				SendingIP: &models.SeedSendingIP{Address: "192.0.2.1", Family: "ipv4"},
			})
			return &d
		}(),
	}
	if !ShouldEnqueueSeedSendingFCrDNS(&public) {
		t.Fatal("expected enqueue without fcrdns")
	}
	public.Diagnostics.V.SendingIP.FCrDNS = &models.SeedSendingIPFCrDNS{Status: "forward_confirmed", CheckedAt: when}
	if ShouldEnqueueSeedSendingFCrDNS(&public) {
		t.Fatal("expected no enqueue when fcrdns stored")
	}
	private := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version:   1,
				SendingIP: &models.SeedSendingIP{Address: "10.0.0.1", Family: "ipv4"},
			})
			return &d
		}(),
	}
	if ShouldEnqueueSeedSendingFCrDNS(&private) {
		t.Fatal("expected no enqueue for private IP")
	}
	cgnat := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version:   1,
				SendingIP: &models.SeedSendingIP{Address: "100.64.0.2", Family: "ipv4"},
			})
			return &d
		}(),
	}
	if ShouldEnqueueSeedSendingFCrDNS(&cgnat) {
		t.Fatal("expected no enqueue for CGNAT")
	}
	authOnly := models.SeedTest{
		AuthenticationResults: db.NewJSON(map[string]any{"spf": map[string]any{"ip_address": "192.0.2.77"}}),
	}
	if !ShouldEnqueueSeedSendingFCrDNS(&authOnly) {
		t.Fatal("expected enqueue from auth when diagnostics absent")
	}
}

func TestPresentSeedSendingIPSkippedAndMismatchCopy(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	skipped := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: "10.0.0.1", Family: "ipv4",
					FCrDNS: &models.SeedSendingIPFCrDNS{Status: "skipped", CheckedAt: when},
				},
			})
			return &d
		}(),
	}
	fc := PresentSeedSendingIP(&skipped)["fcrdns"].(map[string]any)
	if fc["label"] != "Not checked: private or local IP" {
		t.Fatalf("%#v", fc)
	}
	if fc["explanation"] != "" {
		t.Fatal("skipped explanation should be empty")
	}
}

func TestPresentSeedSendingIPUnknownOmitsFCrDNS(t *testing.T) {
	test := models.SeedTest{
		AuthenticationResults: db.NewJSON(map[string]any{}),
	}
	got := PresentSeedSendingIP(&test)
	if got["address"] != seedSendingIPUnknown {
		t.Fatalf("%#v", got)
	}
	if _, ok := got["fcrdns"]; ok {
		t.Fatal("unknown IP should not show fcrdns")
	}
}

func TestPresentSeedSendingIPErrorWithoutMessage(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	test := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: "192.0.2.1",
					Family:  "ipv4",
					FCrDNS:  &models.SeedSendingIPFCrDNS{Status: "error", CheckedAt: when},
				},
			})
			return &d
		}(),
	}
	fc := PresentSeedSendingIP(&test)["fcrdns"].(map[string]any)
	if _, ok := fc["error_message"]; ok {
		t.Fatalf("empty error_message omitted: %#v", fc)
	}
	if fc["retry_hint"] == "" {
		t.Fatal("expected retry hint")
	}
}

func TestPresentSeedSendingIPOlderAuthOnly(t *testing.T) {
	test := models.SeedTest{
		AuthenticationResults: db.NewJSON(map[string]any{
			"spf": map[string]any{"result": "pass", "ip_address": "192.0.2.55"},
		}),
	}
	got := PresentSeedSendingIP(&test)
	if got["address"] != "192.0.2.55" || got["family"] != "ipv4" {
		t.Fatalf("%#v", got)
	}
	fc := got["fcrdns"].(map[string]any)
	if fc["state"] != "pending" {
		t.Fatalf("fcrdns %#v", fc)
	}
}
