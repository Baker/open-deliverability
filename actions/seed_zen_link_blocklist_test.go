package actions

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"

	"app/dnsbl"
	"app/models"
)

func TestSeedZenListingPriorityDefault(t *testing.T) {
	if seedZenListingPriority(seedZenUnknown) != 0 {
		t.Fatal("expected zero priority for unknown class")
	}
}

func TestSeedZenClassifyReturnCode(t *testing.T) {
	cases := map[string]seedZenCodeClass{
		"127.0.0.2":       seedZenListingSBL,
		"127.0.0.7":       seedZenListingXBL,
		"127.0.0.9":       seedZenListingDROP,
		"127.0.0.10":      seedZenPBL,
		"127.0.0.11":      seedZenPBL,
		"127.0.0.8":       seedZenUnknown,
		"127.255.255.254": seedZenRefusal,
		"203.0.113.1":     seedZenUnknown,
		"nope":            seedZenUnknown,
	}
	for code, want := range cases {
		if got := seedZenClassifyReturnCode(code); got != want {
			t.Fatalf("%s = %v want %v", code, got, want)
		}
	}
}

func TestSeedPrepareZenFromAddrs(t *testing.T) {
	d := time.Millisecond
	addr := func(s string) netip.Addr { return netip.MustParseAddr(s) }

	pblOnly, note := seedPrepareZenFromAddrs([]netip.Addr{addr("127.0.0.11")}, d)
	if pblOnly.Status != dnsbl.Clean || note == nil || *note != "zen:pbl" {
		t.Fatalf("pbl only: %#v note=%v", pblOnly, note)
	}

	refused, n := seedPrepareZenFromAddrs([]netip.Addr{addr("127.255.255.252")}, d)
	if refused.Status != dnsbl.Error || refused.ReturnCode != "127.255.255.252" || n != nil {
		t.Fatalf("refusal: %#v", refused)
	}

	unknown, n2 := seedPrepareZenFromAddrs([]netip.Addr{addr("127.0.0.8")}, d)
	if unknown.Status != dnsbl.Listed || unknown.ReturnCode != "127.0.0.8" || n2 != nil {
		t.Fatalf("unknown: %#v", unknown)
	}

	combo, n3 := seedPrepareZenFromAddrs([]netip.Addr{addr("127.0.0.2"), addr("127.0.0.10")}, d)
	if combo.Status != dnsbl.Listed || combo.ReturnCode != "127.0.0.2" || n3 == nil || !strings.Contains(*n3, "zen:pbl") {
		t.Fatalf("combo: %#v note=%v", combo, n3)
	}

	pblRefusal, n5 := seedPrepareZenFromAddrs([]netip.Addr{addr("127.0.0.10"), addr("127.255.255.254")}, d)
	if pblRefusal.Status != dnsbl.Error || pblRefusal.ReturnCode != "127.255.255.254" || n5 != nil {
		t.Fatalf("pbl+refusal: %#v note=%v", pblRefusal, n5)
	}

	listRefusal, _ := seedPrepareZenFromAddrs([]netip.Addr{addr("127.0.0.2"), addr("127.255.255.254")}, d)
	if listRefusal.Status != dnsbl.Listed || listRefusal.ReturnCode != "127.0.0.2" {
		t.Fatalf("listing+refusal: %#v", listRefusal)
	}

	pblUnknown, n7 := seedPrepareZenFromAddrs([]netip.Addr{addr("127.0.0.10"), addr("127.0.0.8")}, d)
	if pblUnknown.Status != dnsbl.Listed || pblUnknown.ReturnCode != "127.0.0.8" || n7 == nil || *n7 != "zen:pbl" {
		t.Fatalf("pbl+unknown: %#v note=%v", pblUnknown, n7)
	}

	clean, n4 := seedPrepareZenFromAddrs(nil, d)
	if clean.Status != dnsbl.Clean || n4 != nil {
		t.Fatalf("empty addrs: %#v", clean)
	}

	nonZen, n8 := seedPrepareZenFromAddrs([]netip.Addr{addr("203.0.113.1")}, d)
	if nonZen.Status != dnsbl.Error || nonZen.ReturnCode != "203.0.113.1" || n8 != nil {
		t.Fatalf("non-zen coded addr: %#v", nonZen)
	}
}

func TestSeedZenLookupFailure(t *testing.T) {
	if seedZenLookupFailure(context.DeadlineExceeded) != "timed out" {
		t.Fatal("deadline")
	}
	var dnsErr net.DNSError
	dnsErr.IsTimeout = true
	if seedZenLookupFailure(&dnsErr) != "timed out" {
		t.Fatal("dns timeout")
	}
	if seedZenLookupFailure(errors.New("other")) != "lookup failed" {
		t.Fatal("other")
	}
}

func TestSeedLinkRowZenHelpers(t *testing.T) {
	zone := &models.Blocklist{Zone: "zen.spamhaus.org", Name: "ZEN"}
	pblNote := "zen:pbl"
	if !seedLinkRowZenHasPBL(models.SeedLinkListing{Blocklist: zone, Note: &pblNote}) {
		t.Fatal("pbl note")
	}
	raw := "127.0.0.8"
	if !seedLinkRowCountsAsSpamListing(models.SeedLinkListing{
		Status: dnsbl.Listed, Blocklist: zone, ReturnCode: &raw,
	}) {
		t.Fatal("unknown listed counts")
	}
	drop := "127.0.0.9"
	if seedZenListingMeaning(drop) != "hijacked network (DROP)" {
		t.Fatal("drop meaning")
	}
	note := seedZenListingStoredNote("127.0.0.4", true)
	if !strings.Contains(note, "compromised") || !strings.Contains(note, seedZenNotePBLSuffix) {
		t.Fatalf("stored note = %q", note)
	}
	pblViaCode := "127.0.0.10"
	if !seedLinkRowZenHasPBL(models.SeedLinkListing{
		Blocklist: zone, Status: dnsbl.Clean, ReturnCode: &pblViaCode,
	}) {
		t.Fatal("pbl via return code on clean row")
	}
}

type stubZenResolver struct {
	addrs []netip.Addr
	err   error
}

func (s stubZenResolver) Lookup(context.Context, string) ([]netip.Addr, error) {
	return s.addrs, s.err
}

func TestSeedQueryZenPaths(t *testing.T) {
	list := models.Blocklist{Zone: "zen.spamhaus.org"}
	if out, _ := seedQueryZen(t.Context(), stubZenResolver{}, "nope", &list, "203.0.113.1"); out.Status != dnsbl.Error {
		t.Fatalf("invalid kind: %#v", out)
	}
	var missing net.DNSError
	missing.IsNotFound = true
	if out, _ := seedQueryZen(t.Context(), stubZenResolver{err: &missing}, "ipv4", &list, "203.0.113.1"); out.Status != dnsbl.Clean {
		t.Fatalf("nxdomain: %#v", out)
	}
	if out, note := seedQueryZen(t.Context(), stubZenResolver{
		addrs: []netip.Addr{netip.MustParseAddr("127.0.0.3")},
	}, "ipv4", &list, "203.0.113.1"); out.Status != dnsbl.Listed || note == nil {
		t.Fatalf("listed: %#v", out)
	}
}
