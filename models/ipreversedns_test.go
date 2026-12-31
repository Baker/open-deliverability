package models_test

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/dnsbl"
	"app/models"
)

func TestReverseDNSViewFromMismatchUsesPtrLines(t *testing.T) {
	addr := netip.MustParseAddr("198.18.0.10")
	stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
		Status: dnsbl.FCrDNSMismatch,
		Forwards: []dnsbl.FCrDNSForwardLookup{{
			Name:  "mail.example.com.",
			Addrs: []netip.Addr{netip.MustParseAddr("198.18.0.99")},
		}},
	})
	row := &models.IPReverseDNS{Result: db.NewJSON(stored)}
	view := models.ReverseDNSViewFrom(row)
	if strings.Contains(view.Detail, "198.18.0.99") {
		t.Fatalf("detail should not echo forward addrs: %q", view.Detail)
	}
	if len(view.PtrLines) != 1 || !strings.Contains(view.PtrLines[0].Detail, "198.18.0.99") {
		t.Fatalf("ptr_lines = %#v", view.PtrLines)
	}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "forwards") {
		t.Fatalf("leaked forwards: %s", raw)
	}
}

func TestReverseDNSViewFromSkipKinds(t *testing.T) {
	v6ULA := netip.MustParseAddr("fd12::1")
	for _, tc := range []struct {
		addr   netip.Addr
		kind   string
		needle string
	}{
		{netip.MustParseAddr("10.0.0.1"), "private", "private address"},
		{v6ULA, "private", "private address"},
		{netip.MustParseAddr("127.0.0.1"), "loopback", "loopback"},
		{netip.MustParseAddr("fe80::1"), "link-local", "link-local"},
		{netip.MustParseAddr("100.64.0.1"), "cgnat", "carrier-grade NAT"},
		{netip.MustParseAddr("224.0.0.1"), "multicast", "multicast"},
		{netip.MustParseAddr("0.0.0.0"), "unspecified", "unspecified"},
		{netip.MustParseAddr("0.1.2.3"), "this-network", `means "this network"`},
		{netip.MustParseAddr("250.0.0.1"), "reserved", "reserved"},
		{netip.MustParseAddr("255.255.255.255"), "broadcast", "broadcast"},
		{netip.MustParseAddr("203.0.113.5"), "documentation", "documentation"},
		{netip.MustParseAddr("198.18.0.10"), "benchmarking", "benchmarking"},
		{netip.MustParseAddr("fec0::1"), "non-public", "isn't a public sending IP"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			stored := models.IPReverseDNSResultFrom(tc.addr, dnsbl.FCrDNSResult{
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
	addr := netip.MustParseAddr("198.18.0.5")

	t.Run("forward_confirmed", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{Status: dnsbl.FCrDNSForwardConfirmed})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if !strings.Contains(view.Detail, "forward-confirmed reverse DNS") {
			t.Fatalf("detail = %q", view.Detail)
		}
	})

	t.Run("mismatch_forward_without_addrs", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSMismatch,
			Forwards: []dnsbl.FCrDNSForwardLookup{{
				Name: "empty.example.com.", Outcome: dnsbl.OutcomeNoData, Family: "a",
			}},
		})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if len(view.PtrLines) != 1 || !strings.Contains(view.PtrLines[0].Detail, "has no IPv4 (A) address") {
			t.Fatalf("ptr_lines = %#v", view.PtrLines)
		}
	})

	t.Run("mismatch_names_only", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSMismatch,
			Names:  []string{"a.example.com", "b.example.com"},
		})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if !strings.Contains(view.Detail, "mailbox providers") {
			t.Fatalf("detail = %q", view.Detail)
		}
	})

	t.Run("error_without_reason", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{Status: dnsbl.FCrDNSError})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if !strings.Contains(view.Detail, "Check now") {
			t.Fatalf("detail = %q", view.Detail)
		}
		if strings.Contains(view.Detail, "You can also update") {
			t.Fatalf("missing should not suggest A/AAAA update: %q", view.Detail)
		}
	})

	t.Run("mismatch_has_alternate_sentence", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{Status: dnsbl.FCrDNSMismatch})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if !strings.Contains(view.Detail, "You can also update that hostname's A/AAAA record") {
			t.Fatalf("detail = %q", view.Detail)
		}
	})

	t.Run("truncated_lookup_error_detail", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
			Status:    dnsbl.FCrDNSError,
			ErrReason: dnsbl.FCrDNSTruncatedReason(),
			Truncated: true,
		})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if !strings.Contains(view.Detail, dnsbl.FCrDNSTruncatedReason()) {
			t.Fatalf("detail = %q", view.Detail)
		}
		if strings.Contains(view.Detail, "Check again after removing") {
			t.Fatalf("footer belongs in partial footer, not detail: %q", view.Detail)
		}
	})

	t.Run("truncated_partial_no_match_detail", func(t *testing.T) {
		names := make([]string, 12)
		for i := range names {
			names[i] = fmt.Sprintf("ptr%d.example.com", i)
		}
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSPartialNoMatch, Names: names, Truncated: true,
		})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if view.Label != "No match in the first 10 PTR names" {
			t.Fatalf("label = %q", view.Label)
		}
		if !strings.Contains(view.Detail, "Only the first 10 PTR names were checked") {
			t.Fatalf("detail = %q", view.Detail)
		}
		if view.PartialUncheckedHint == "" || len(view.PartialUncheckedNames) != 2 {
			t.Fatalf("partial hint=%q unchecked=%#v", view.PartialUncheckedHint, view.PartialUncheckedNames)
		}
		if view.PartialSummary != "2 more names were not checked." {
			t.Fatalf("partial_summary = %q", view.PartialSummary)
		}
		if view.PartialFooter != "" || strings.Contains(view.PartialNote, "Check again after removing") {
			t.Fatalf("footer=%q partial_note=%q", view.PartialFooter, view.PartialNote)
		}
	})

	t.Run("truncated_reason_lowercase", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSError, ErrReason: strings.ToLower(dnsbl.FCrDNSTruncatedReason()), Truncated: true,
		})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if !strings.Contains(view.Detail, dnsbl.FCrDNSTruncatedReason()) {
			t.Fatalf("detail = %q", view.Detail)
		}
	})

	t.Run("root_ptr_line_from_names_when_forwards_empty", func(t *testing.T) {
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSMismatch, Names: []string{"."},
		})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if len(view.PtrLines) != 1 || !strings.Contains(view.PtrLines[0].Detail, "DNS root") {
			t.Fatalf("ptr_lines = %#v", view.PtrLines)
		}
	})

	t.Run("truncated_confirmed_partial_note", func(t *testing.T) {
		names := make([]string, 12)
		for i := range names {
			names[i] = fmt.Sprintf("ptr%d.example.com", i)
		}
		forwards := make([]dnsbl.FCrDNSForwardLookup, 10)
		for i := range forwards {
			forwards[i] = dnsbl.FCrDNSForwardLookup{
				Name:  names[i],
				Addrs: []netip.Addr{addr},
			}
		}
		stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
			Status:    dnsbl.FCrDNSForwardConfirmed,
			Names:     names,
			Forwards:  forwards,
			Confirmed: names[0],
			Truncated: true,
		})
		view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
		if view.Label != "Reverse DNS confirmed" {
			t.Fatalf("label = %q", view.Label)
		}
		if view.PartialSummary == "" || !strings.Contains(view.PartialNote, "ptr10.example.com") {
			t.Fatalf("summary=%q partial_note = %q", view.PartialSummary, view.PartialNote)
		}
		if len(view.PtrLines) != 10 {
			t.Fatalf("ptr_lines len = %d", len(view.PtrLines))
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

func TestReverseDNSViewRootPTRMismatch(t *testing.T) {
	addr := netip.MustParseAddr("198.18.0.10")
	stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
		Status:    dnsbl.FCrDNSMismatch,
		Names:     []string{"."},
		ErrReason: "root_ptr",
		Forwards: []dnsbl.FCrDNSForwardLookup{{
			Name: ".",
		}},
	})
	view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
	if !strings.Contains(view.Detail, `DNS root`) || !strings.Contains(view.Detail, "mailbox providers") {
		t.Fatalf("detail = %q", view.Detail)
	}
	if !strings.Contains(view.Detail, "Ask your hosting or IP provider") {
		t.Fatalf("detail = %q", view.Detail)
	}
	if len(view.PtrLines) != 1 || view.PtrLines[0].Name != `"."` {
		t.Fatalf("ptr_lines = %#v", view.PtrLines)
	}
}

func TestReverseDNSViewSkipTranslatedIPv4UsesDefaultDetail(t *testing.T) {
	translated := netip.MustParseAddr("::ffff:0:93.184.216.20")
	stored := models.IPReverseDNSResultFrom(translated, dnsbl.FCrDNSResult{
		Status:   dnsbl.FCrDNSSkipped,
		SkipKind: "reserved",
	})
	view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
	if strings.Contains(view.Detail, "reserved address") {
		t.Fatalf("detail = %q", view.Detail)
	}
	if !strings.Contains(view.Detail, "isn't a public sending IP") {
		t.Fatalf("detail = %q", view.Detail)
	}
}

func TestReverseDNSViewLegacyTruncatedMismatchAsPartialNoMatch(t *testing.T) {
	addr := netip.MustParseAddr("93.184.216.16")
	names := make([]string, 12)
	for i := range names {
		names[i] = fmt.Sprintf("ptr%d.example.com", i)
	}
	stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
		Status:    dnsbl.FCrDNSMismatch,
		Names:     names,
		Truncated: true,
	})
	view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
	if view.Label != "No match in the first 10 PTR names" {
		t.Fatalf("label = %q", view.Label)
	}
	if view.PartialSummary != "2 more names were not checked." {
		t.Fatalf("partial_summary = %q", view.PartialSummary)
	}
}

func TestReverseDNSPartialConfirmedSingularUnchecked(t *testing.T) {
	addr := netip.MustParseAddr("93.184.216.16")
	names := make([]string, 11)
	for i := range names {
		names[i] = fmt.Sprintf("ptr%d.example.com", i)
	}
	forwards := make([]dnsbl.FCrDNSForwardLookup, 10)
	for i := range forwards {
		forwards[i] = dnsbl.FCrDNSForwardLookup{
			Name:  names[i],
			Addrs: []netip.Addr{addr},
		}
	}
	stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
		Status:    dnsbl.FCrDNSForwardConfirmed,
		Names:     names,
		Forwards:  forwards,
		Confirmed: names[0],
		Truncated: true,
	})
	view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
	want := "We checked the first 10 PTR names; one resolves back to this IP. 1 more name was not checked."
	if view.PartialSummary != want {
		t.Fatalf("partial_summary = %q want %q", view.PartialSummary, want)
	}
}

func TestReverseDNSViewSkipKindDefault(t *testing.T) {
	addr := netip.MustParseAddr("198.18.0.1")
	stored := models.IPReverseDNSResultFrom(addr, dnsbl.FCrDNSResult{
		Status:   dnsbl.FCrDNSSkipped,
		SkipKind: "other",
	})
	view := models.ReverseDNSViewFrom(&models.IPReverseDNS{Result: db.NewJSON(stored)})
	if !strings.Contains(view.Detail, "isn't a public sending IP") {
		t.Fatalf("detail = %q", view.Detail)
	}
}

func TestDisplayIPAddrUnmapsIPv4Mapped(t *testing.T) {
	mapped := netip.MustParseAddr("::ffff:198.18.0.10")
	stored := models.IPReverseDNSResultFrom(mapped, dnsbl.FCrDNSResult{Status: dnsbl.FCrDNSMissing})
	if stored.Address != "198.18.0.10" {
		t.Fatalf("address = %q", stored.Address)
	}
}
