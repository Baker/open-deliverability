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
