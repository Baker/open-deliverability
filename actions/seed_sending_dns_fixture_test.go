package actions

import (
	"context"
	"net/netip"
	"testing"

	"app/dnsbl"
)

func TestSeedSendingPTRTimeoutProducesFCrDNSError(t *testing.T) {
	addr := netip.MustParseAddr("93.184.216.55")
	lookup := SeedSendingRecordLookup{
		PTR: map[string]dnsbl.PTRAnswer{
			addr.String(): SeedSendingPTRTimeout(context.DeadlineExceeded),
		},
	}
	got := dnsbl.ForwardConfirmedReverseDNS(context.Background(), lookup, addr)
	if got.Status != dnsbl.FCrDNSError {
		t.Fatalf("status = %s", got.Status)
	}
}

func TestSeedSendingPTRTimeoutDefaultsError(t *testing.T) {
	addr := netip.MustParseAddr("93.184.216.56")
	lookup := SeedSendingRecordLookup{
		PTR: map[string]dnsbl.PTRAnswer{
			addr.String(): SeedSendingPTRTimeout(nil),
		},
	}
	got := dnsbl.ForwardConfirmedReverseDNS(context.Background(), lookup, addr)
	if got.Status != dnsbl.FCrDNSError {
		t.Fatalf("status = %s", got.Status)
	}
}

func TestSeedSendingRecordLookupPTRUsesUnmappedKey(t *testing.T) {
	mapped := netip.MustParseAddr("::ffff:93.184.216.57")
	lookup := SeedSendingRecordLookup{
		PTR: map[string]dnsbl.PTRAnswer{
			mapped.Unmap().String(): {Names: []string{"ptr.example.com"}},
		},
		A: map[string]dnsbl.AAnswer{
			"ptr.example.com": {Addrs: []netip.Addr{mapped.Unmap()}},
		},
	}
	got := dnsbl.ForwardConfirmedReverseDNS(context.Background(), lookup, mapped)
	if got.Status != dnsbl.FCrDNSForwardConfirmed {
		t.Fatalf("status = %s", got.Status)
	}
}
