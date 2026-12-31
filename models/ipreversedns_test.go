package models_test

import (
	"encoding/json"
	"net/netip"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/dnsbl"
	"app/models"
)

func TestReverseDNSViewFromMismatchDetail(t *testing.T) {
	addr := netip.MustParseAddr("203.0.113.10")
	stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
		Status: dnsbl.FCrDNSMismatch,
		Forwards: []dnsbl.FCrDNSForwardLookup{{
			Name:  "mail.example.com",
			Addrs: []netip.Addr{netip.MustParseAddr("203.0.113.99")},
		}},
	})
	row := &models.IPReverseDNS{Result: db.NewJSON(stored)}
	view := models.ReverseDNSViewFrom(row)
	if !strings.Contains(view.Detail, "mail.example.com") || !strings.Contains(view.Detail, "203.0.113.99") {
		t.Fatalf("detail = %q", view.Detail)
	}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "forward_confirmed") && view.Label == view.Detail {
		t.Fatalf("unexpected json: %s", raw)
	}
}

func TestReverseDNSViewFromSkipKinds(t *testing.T) {
	addr := netip.MustParseAddr("10.0.0.1")
	for _, tc := range []struct {
		kind   string
		needle string
	}{
		{"private", "RFC 1918"},
		{"loopback", "loopback"},
		{"link-local", "link-local"},
		{"cgnat", "carrier-grade NAT"},
		{"multicast", "multicast"},
		{"unspecified", "unspecified"},
		{"documentation", "not checked on the public internet"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
				Status:   dnsbl.FCrDNSSkipped,
				SkipKind: tc.kind,
			})
			view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
			if !strings.Contains(view.Detail, tc.needle) {
				t.Fatalf("detail = %q, want needle %q", view.Detail, tc.needle)
			}
		})
	}
}

func TestReverseDNSViewFromStatusBranches(t *testing.T) {
	addr := netip.MustParseAddr("203.0.113.5")

	t.Run("forward_confirmed_without_confirmed_name", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{Status: dnsbl.FCrDNSForwardConfirmed})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if view.Detail != "A PTR name forwards back to this IP." {
			t.Fatalf("detail = %q", view.Detail)
		}
	})

	t.Run("mismatch_forward_without_addrs", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSMismatch,
			Forwards: []dnsbl.FCrDNSForwardLookup{{
				Name: "empty.example.com",
			}},
			Names: []string{"ptr.example.com"},
		})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if !strings.Contains(view.Detail, "ptr.example.com") {
			t.Fatalf("detail = %q", view.Detail)
		}
	})

	t.Run("mismatch_names_only", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSMismatch,
			Names:  []string{"a.example.com", "b.example.com"},
		})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if !strings.Contains(view.Detail, "a.example.com") || !strings.Contains(view.Detail, "203.0.113.5") {
			t.Fatalf("detail = %q", view.Detail)
		}
	})

	t.Run("mismatch_empty_forwards_and_names", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{Status: dnsbl.FCrDNSMismatch})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if view.Detail != "PTR names do not forward-confirm to this IP." {
			t.Fatalf("detail = %q", view.Detail)
		}
	})

	t.Run("error_without_reason", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{Status: dnsbl.FCrDNSError})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if !strings.Contains(view.Detail, "retry") {
			t.Fatalf("detail = %q", view.Detail)
		}
	})

	t.Run("unknown_status", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{Status: "weird"})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if view.Label != "Reverse DNS status is unknown" || view.Detail != "" {
			t.Fatalf("label=%q detail=%q", view.Label, view.Detail)
		}
	})
}
