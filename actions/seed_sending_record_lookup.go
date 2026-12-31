package actions

import (
	"context"
	"net/netip"

	"app/dnsbl"
)

// SeedSendingRecordLookup implements dnsbl.RecordLookup for S5 tests and dev fixtures.
type SeedSendingRecordLookup struct {
	PTR  map[string]dnsbl.PTRAnswer
	A    map[string]dnsbl.AAnswer
	AAAA map[string]dnsbl.AAAAAnswer
}

func (s SeedSendingRecordLookup) LookupMX(context.Context, string) dnsbl.MXAnswer {
	return dnsbl.MXAnswer{}
}

func (s SeedSendingRecordLookup) LookupTXT(context.Context, string) dnsbl.TXTAnswer {
	return dnsbl.TXTAnswer{}
}

func (s SeedSendingRecordLookup) LookupPTR(_ context.Context, addr netip.Addr) dnsbl.PTRAnswer {
	for _, key := range []string{addr.String(), addr.Unmap().String()} {
		if ans, ok := s.PTR[key]; ok {
			return ans
		}
	}
	return dnsbl.PTRAnswer{}
}

func (s SeedSendingRecordLookup) LookupA(_ context.Context, name string) dnsbl.AAnswer {
	if ans, ok := s.A[name]; ok {
		return ans
	}
	return dnsbl.AAnswer{}
}

func (s SeedSendingRecordLookup) LookupAAAA(_ context.Context, name string) dnsbl.AAAAAnswer {
	if ans, ok := s.AAAA[name]; ok {
		return ans
	}
	return dnsbl.AAAAAnswer{}
}
