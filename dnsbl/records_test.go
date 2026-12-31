package dnsbl

import (
	"context"
	"net/netip"
)

type fakeRecordLookup struct {
	mx   MXAnswer
	txt  TXTAnswer
	ptr  PTRAnswer
	a    AAnswer
	aaaa AAAAAnswer
}

func (f *fakeRecordLookup) LookupMX(context.Context, string) MXAnswer   { return f.mx }
func (f *fakeRecordLookup) LookupTXT(context.Context, string) TXTAnswer { return f.txt }
func (f *fakeRecordLookup) LookupPTR(context.Context, netip.Addr) PTRAnswer {
	return f.ptr
}
func (f *fakeRecordLookup) LookupA(context.Context, string) AAnswer       { return f.a }
func (f *fakeRecordLookup) LookupAAAA(context.Context, string) AAAAAnswer { return f.aaaa }

type scriptedRecordLookup struct {
	ptr    map[string]PTRAnswer
	a      map[string]AAnswer
	aaaa   map[string]AAAAAnswer
	called int
}

func (s *scriptedRecordLookup) LookupMX(context.Context, string) MXAnswer {
	s.called++
	return MXAnswer{}
}
func (s *scriptedRecordLookup) LookupTXT(context.Context, string) TXTAnswer {
	s.called++
	return TXTAnswer{}
}
func (s *scriptedRecordLookup) LookupPTR(_ context.Context, addr netip.Addr) PTRAnswer {
	s.called++
	if s.ptr == nil {
		return PTRAnswer{}
	}
	if ans, ok := s.ptr[addr.String()]; ok {
		return ans
	}
	return PTRAnswer{lookupMeta: lookupMeta{Outcome: OutcomeNoData}}
}
func (s *scriptedRecordLookup) LookupA(_ context.Context, name string) AAnswer {
	s.called++
	if s.a == nil {
		return AAnswer{}
	}
	if ans, ok := s.a[name]; ok {
		return ans
	}
	if ans, ok := s.a[recordFQDN(name)]; ok {
		return ans
	}
	return AAnswer{lookupMeta: lookupMeta{Outcome: OutcomeNoData}}
}
func (s *scriptedRecordLookup) LookupAAAA(_ context.Context, name string) AAAAAnswer {
	s.called++
	if s.aaaa == nil {
		return AAAAAnswer{}
	}
	if ans, ok := s.aaaa[name]; ok {
		return ans
	}
	if ans, ok := s.aaaa[recordFQDN(name)]; ok {
		return ans
	}
	return AAAAAnswer{lookupMeta: lookupMeta{Outcome: OutcomeNoData}}
}
