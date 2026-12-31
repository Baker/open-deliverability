package actions

import (
	"fmt"
	"net/netip"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/dnsbl"
	"app/models"
)

func TestSendingIPFromAuth(t *testing.T) {
	addr, family, ok := sendingIPFromAuth(map[string]any{
		"spf": map[string]any{"result": "pass", "ip_address": "::ffff:93.184.216.1"},
	})
	if !ok || addr != "93.184.216.1" || family != "ipv4" {
		t.Fatalf("got %q %q ok=%v", addr, family, ok)
	}
	addr6, family6, ok6 := sendingIPFromAuth(map[string]any{
		"spf": map[string]any{"ip_address": "2620:0:862:ed1a::1"},
	})
	if !ok6 || addr6 != "2620:0:862:ed1a::1" || family6 != "ipv6" {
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

func seedTestFCrDNS(addr string, got dnsbl.FCrDNSResult, when time.Time) *models.SeedSendingIPFCrDNS {
	parsed := netip.MustParseAddr(addr)
	return &models.SeedSendingIPFCrDNS{
		CheckedAt: when,
		Result:    models.IPReverseDNSResultFrom(parsed, got),
	}
}

func TestPresentSeedSendingIPStates(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	addr := "93.184.216.4"
	test := models.SeedTest{
		AuthenticationResults: db.NewJSON(map[string]any{}),
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: addr,
					Family:  "ipv4",
					FCrDNS: seedTestFCrDNS(addr, dnsbl.FCrDNSResult{
						Status: dnsbl.FCrDNSError, ErrReason: "timed out",
					}, when),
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
	if fc["detail"] == "" {
		t.Fatalf("detail %#v", fc)
	}
	if _, ok := fc["ErrReason"]; ok {
		t.Fatal("leaked resolver field")
	}
}

func TestPresentSeedSendingIPPartialNoMatch(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	addr := "93.184.216.10"
	names := make([]string, 12)
	for i := range names {
		names[i] = fmt.Sprintf("ptr%d.example.com", i)
	}
	test := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: addr, Family: "ipv4",
					FCrDNS: seedTestFCrDNS(addr, dnsbl.FCrDNSResult{
						Status: dnsbl.FCrDNSPartialNoMatch, Names: names, Truncated: true,
					}, when),
				},
			})
			return &d
		}(),
	}
	fc := PresentSeedSendingIP(&test)["fcrdns"].(map[string]any)
	if fc["status"] != "partial_no_match" {
		t.Fatalf("status %#v", fc)
	}
	if fc["label"] != "No match in the first 10 PTR names" {
		t.Fatalf("label %#v", fc)
	}
	if fc["partial_summary"] != "2 more names were not checked." {
		t.Fatalf("summary %#v", fc["partial_summary"])
	}
}

func TestPresentSeedSendingIPPartialSingular(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	addr := "93.184.216.11"
	names := make([]string, 11)
	for i := range names {
		names[i] = fmt.Sprintf("n%d.example.com", i)
	}
	test := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: addr, Family: "ipv4",
					FCrDNS: seedTestFCrDNS(addr, dnsbl.FCrDNSResult{
						Status: dnsbl.FCrDNSPartialNoMatch, Names: names, Truncated: true,
					}, when),
				},
			})
			return &d
		}(),
	}
	fc := PresentSeedSendingIP(&test)["fcrdns"].(map[string]any)
	if fc["partial_summary"] != "1 more name was not checked." {
		t.Fatalf("summary %#v", fc["partial_summary"])
	}
}

func TestPresentSeedSendingIPSkippedCopy(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	addr := "10.0.0.1"
	test := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: addr, Family: "ipv4",
					FCrDNS: seedTestFCrDNS(addr, dnsbl.FCrDNSResult{
						Status: dnsbl.FCrDNSSkipped, SkipKind: "private",
					}, when),
				},
			})
			return &d
		}(),
	}
	fc := PresentSeedSendingIP(&test)["fcrdns"].(map[string]any)
	if fc["label"] != "Not checked: not a public sending IP" {
		t.Fatalf("label %#v", fc)
	}
}

func TestPresentSeedSendingIPTranslatedSkip(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	addr := "::ffff:0:93.184.216.5"
	test := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: addr, Family: "ipv6",
					FCrDNS: seedTestFCrDNS(addr, dnsbl.FCrDNSResult{
						Status: dnsbl.FCrDNSSkipped, SkipKind: "non-public",
					}, when),
				},
			})
			return &d
		}(),
	}
	fc := PresentSeedSendingIP(&test)["fcrdns"].(map[string]any)
	detail, _ := fc["detail"].(string)
	if detail == "" || !strings.Contains(detail, "isn't a public sending IP") {
		t.Fatalf("detail %#v", fc["detail"])
	}
}

func TestPresentSeedSendingIPConfirmed(t *testing.T) {
	when := time.Now().UTC()
	addr := "93.184.216.1"
	test := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: addr,
					FCrDNS: seedTestFCrDNS(addr, dnsbl.FCrDNSResult{
						Status: dnsbl.FCrDNSForwardConfirmed, Confirmed: "mail.example.com",
						Names: []string{"mail.example.com"},
					}, when),
				},
			})
			return &d
		}(),
	}
	fc := PresentSeedSendingIP(&test)["fcrdns"].(map[string]any)
	if fc["confirmed"] != "mail.example.com" {
		t.Fatalf("%#v", fc)
	}
}

func TestPresentSeedSendingIPAllFCrDNSLabels(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	addr := "93.184.216.1"
	statuses := []string{"forward_confirmed", "missing", "mismatch", "partial_no_match", "error", "skipped", "other"}
	for _, status := range statuses {
		test := models.SeedTest{
			Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
				d := db.NewJSON(models.SeedTestDiagnostics{
					Version: 1,
					SendingIP: &models.SeedSendingIP{
						Address: addr,
						Family:  "ipv4",
						FCrDNS: seedTestFCrDNS(addr, dnsbl.FCrDNSResult{
							Status: dnsbl.FCrDNSStatus(status),
						}, when),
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
	AttachSeedSendingIP(nil, map[string]any{"spf": map[string]any{"ip_address": "93.184.216.1"}})
}

func TestAttachSeedSendingIPStoresAddress(t *testing.T) {
	diag := models.SeedTestDiagnostics{Version: 1}
	AttachSeedSendingIP(&diag, map[string]any{"spf": map[string]any{"ip_address": "93.184.216.44"}})
	if diag.SendingIP == nil || diag.SendingIP.Address != "93.184.216.44" {
		t.Fatalf("%#v", diag.SendingIP)
	}
}

func TestShouldEnqueueSeedSendingFCrDNS(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	public := models.SeedTest{
		AuthenticationResults: db.NewJSON(map[string]any{"spf": map[string]any{"ip_address": "93.184.216.1"}}),
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version:   1,
				SendingIP: &models.SeedSendingIP{Address: "93.184.216.1", Family: "ipv4"},
			})
			return &d
		}(),
	}
	if !ShouldEnqueueSeedSendingFCrDNS(&public) {
		t.Fatal("expected enqueue without fcrdns")
	}
	public.Diagnostics.V.SendingIP.FCrDNS = seedTestFCrDNS("93.184.216.1", dnsbl.FCrDNSResult{
		Status: dnsbl.FCrDNSForwardConfirmed,
	}, when)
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
	if !ShouldEnqueueSeedSendingFCrDNS(&private) {
		t.Fatal("expected enqueue for private IP until job stores skipped result")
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
	if !ShouldEnqueueSeedSendingFCrDNS(&cgnat) {
		t.Fatal("expected enqueue for CGNAT until skipped stored")
	}
	authOnly := models.SeedTest{
		AuthenticationResults: db.NewJSON(map[string]any{"spf": map[string]any{"ip_address": "93.184.216.77"}}),
	}
	if !ShouldEnqueueSeedSendingFCrDNS(&authOnly) {
		t.Fatal("expected enqueue from auth when diagnostics absent")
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

func TestPresentSeedSendingIPErrorRetryHint(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	addr := "93.184.216.4"
	test := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: addr,
					Family:  "ipv4",
					FCrDNS: seedTestFCrDNS(addr, dnsbl.FCrDNSResult{
						Status: dnsbl.FCrDNSError,
					}, when),
				},
			})
			return &d
		}(),
	}
	fc := PresentSeedSendingIP(&test)["fcrdns"].(map[string]any)
	if fc["retry_hint"] == "" {
		t.Fatal("expected retry hint")
	}
}

func TestPresentSeedSendingIPMismatchPtrLines(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	addr := "93.184.216.36"
	other := netip.MustParseAddr("93.184.216.99")
	test := models.SeedTest{
		Diagnostics: func() *db.JSON[models.SeedTestDiagnostics] {
			d := db.NewJSON(models.SeedTestDiagnostics{
				Version: 1,
				SendingIP: &models.SeedSendingIP{
					Address: addr, Family: "ipv4",
					FCrDNS: seedTestFCrDNS(addr, dnsbl.FCrDNSResult{
						Status: dnsbl.FCrDNSMismatch,
						Names:  []string{"wrong.example.com"},
						Forwards: []dnsbl.FCrDNSForwardLookup{{
							Name: "wrong.example.com", Outcome: dnsbl.OutcomeOK, Addrs: []netip.Addr{other},
						}},
					}, when),
				},
			})
			return &d
		}(),
	}
	fc := PresentSeedSendingIP(&test)["fcrdns"].(map[string]any)
	lines, ok := fc["ptr_lines"].([]any)
	if !ok || len(lines) == 0 {
		t.Fatalf("ptr_lines %#v", fc["ptr_lines"])
	}
}

func TestPresentSeedSendingIPOlderAuthOnly(t *testing.T) {
	test := models.SeedTest{
		AuthenticationResults: db.NewJSON(map[string]any{
			"spf": map[string]any{"result": "pass", "ip_address": "93.184.216.55"},
		}),
	}
	got := PresentSeedSendingIP(&test)
	if got["address"] != "93.184.216.55" || got["family"] != "ipv4" {
		t.Fatalf("%#v", got)
	}
	fc := got["fcrdns"].(map[string]any)
	if fc["state"] != "pending" {
		t.Fatalf("fcrdns %#v", fc)
	}
}
