package dnshealth

import (
	"context"
	"net/netip"

	"app/dnsbl"
	"app/models"
)

func CheckReverseDNS(ctx context.Context, lookup dnsbl.RecordLookup, address string) models.IPReverseDNSResult {
	addr, err := netip.ParseAddr(address)
	if err != nil {
		got := dnsbl.FCrDNSResult{
			Status:    dnsbl.FCrDNSError,
			ErrReason: "invalid IP address",
		}
		return models.IPReverseDNSResultFrom(addr, got)
	}
	got := dnsbl.ForwardConfirmedReverseDNS(ctx, lookup, addr)
	return models.IPReverseDNSResultFrom(addr, got)
}
