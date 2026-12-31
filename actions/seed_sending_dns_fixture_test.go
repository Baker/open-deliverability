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
