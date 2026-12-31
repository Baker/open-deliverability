package models_test

import (
	"net/netip"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/dnsbl"
	"app/models"
)

func TestPtrForwardLineForwardFailures(t *testing.T) {
	monitor := netip.MustParseAddr("93.184.216.10")
	tests := []struct {
		name    string
		outcome dnsbl.Outcome
		err     string
		want    string
	}{
		{"servfail", dnsbl.OutcomeError, "DNS server failed", "Couldn't look up mail.example.com. DNS server failed."},
		{"refused", dnsbl.OutcomeError, "DNS lookup failed", "Couldn't look up mail.example.com. DNS lookup failed."},
		{"timeout", dnsbl.OutcomeTimeout, "DNS lookup timed out", "Couldn't look up mail.example.com. DNS lookup timed out."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stored := models.IPReverseDNSResultFrom(monitor, dnsbl.FCrDNSResult{
				Status: dnsbl.FCrDNSError,
				Forwards: []dnsbl.FCrDNSForwardLookup{{
					Name: "mail.example.com.", Family: "a", Outcome: tc.outcome, ErrReason: tc.err,
				}},
			})
			view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
			if len(view.PtrLines) != 1 || view.PtrLines[0].Detail != tc.want {
				t.Fatalf("detail = %q, want %q", view.PtrLines[0].Detail, tc.want)
			}
		})
	}
}

func TestPtrForwardLineWrongFamilyOnly(t *testing.T) {
	t.Run("ipv4 monitor no A", func(t *testing.T) {
		monitor := netip.MustParseAddr("93.184.216.10")
		stored := models.IPReverseDNSResultFrom(monitor, dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSMismatch,
			Forwards: []dnsbl.FCrDNSForwardLookup{{
				Name: "a.example.com.", Family: "a", Outcome: dnsbl.OutcomeNoData,
			}},
		})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		want := "a.example.com. has no IPv4 (A) address."
		if len(view.PtrLines) != 1 || view.PtrLines[0].Detail != want {
			t.Fatalf("detail = %q, want %q", view.PtrLines[0].Detail, want)
		}
	})
	t.Run("ipv6 monitor no AAAA", func(t *testing.T) {
		monitor := netip.MustParseAddr("2606:4700::10")
		stored := models.IPReverseDNSResultFrom(monitor, dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSMismatch,
			Forwards: []dnsbl.FCrDNSForwardLookup{{
				Name: "v6.example.com.", Family: "aaaa", Outcome: dnsbl.OutcomeNXDomain,
			}},
		})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		want := "v6.example.com. has no IPv6 (AAAA) address."
		if len(view.PtrLines) != 1 || view.PtrLines[0].Detail != want {
			t.Fatalf("detail = %q, want %q", view.PtrLines[0].Detail, want)
		}
	})
}

func TestConfirmedWithForwardFailureShowsCaveat(t *testing.T) {
	monitor := netip.MustParseAddr("93.184.216.10")
	good := "good.example.com."
	bad := "bad.example.com."
	stored := models.IPReverseDNSResultFrom(monitor, dnsbl.FCrDNSResult{
		Status: dnsbl.FCrDNSForwardConfirmed, Confirmed: good, AnyForwardErrors: true,
		Forwards: []dnsbl.FCrDNSForwardLookup{
			{Name: bad, Family: "a", Outcome: dnsbl.OutcomeError, ErrReason: "DNS lookup failed"},
			{Name: good, Family: "a", Outcome: dnsbl.OutcomeOK, Addrs: []netip.Addr{monitor}},
		},
	})
	view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
	if view.PtrCaveat == "" {
		t.Fatal("expected ptr_caveat")
	}
	if !strings.Contains(view.PtrLines[0].Detail, "Couldn't look up bad.example.com") {
		t.Fatalf("bad line = %q", view.PtrLines[0].Detail)
	}
}

func TestPtrForwardLineLegacyMissingOutcome(t *testing.T) {
	monitor := netip.MustParseAddr("93.184.216.10")
	stored := models.IPReverseDNSResult{
		Status:  string(dnsbl.FCrDNSMismatch),
		Address: monitor.String(),
		Forwards: []models.IPReverseDNSForward{{
			Name: "legacy.example.com.",
		}},
	}
	view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
	want := "The result for this PTR name was not recorded. Choose Check now to refresh it."
	if len(view.PtrLines) != 1 || view.PtrLines[0].Detail != want {
		t.Fatalf("detail = %q want %q", view.PtrLines[0].Detail, want)
	}
}

func TestLegacyRawForwardErrorResanitized(t *testing.T) {
	monitor := netip.MustParseAddr("93.184.216.10")
	stored := models.IPReverseDNSResult{
		Status:  string(dnsbl.FCrDNSError),
		Address: monitor.String(),
		Error:   "dns: rcode REFUSED.",
	}
	view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
	if strings.Contains(view.Detail, "rcode") {
		t.Fatalf("detail = %q", view.Detail)
	}
	if !strings.Contains(view.Detail, "DNS lookup failed") {
		t.Fatalf("detail = %q", view.Detail)
	}
}
