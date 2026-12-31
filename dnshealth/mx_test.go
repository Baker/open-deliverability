package dnshealth

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"

	"app/dnsbl"
	"app/models"
)

type mxLookup struct {
	answer dnsbl.MXAnswer
}

func (m *mxLookup) LookupMX(context.Context, string) dnsbl.MXAnswer { return m.answer }
func (m *mxLookup) LookupTXT(context.Context, string) dnsbl.TXTAnswer {
	return dnsbl.TXTAnswer{}
}
func (m *mxLookup) LookupPTR(context.Context, netip.Addr) dnsbl.PTRAnswer {
	return dnsbl.PTRAnswer{}
}
func (m *mxLookup) LookupA(context.Context, string) dnsbl.AAnswer { return dnsbl.AAnswer{} }
func (m *mxLookup) LookupAAAA(context.Context, string) dnsbl.AAAAAnswer {
	return dnsbl.AAAAAnswer{}
}

func TestCheckMXOK(t *testing.T) {
	lookup := &mxLookup{answer: dnsbl.SyntheticMXAnswer(dnsbl.OutcomeOK, []*net.MX{
		{Host: "mail.example.com.", Pref: 20},
		{Host: "mx.example.com.", Pref: 10},
	}, nil)}
	got := CheckMX(context.Background(), lookup, "example.com")
	if got.Status != models.MXStatusOK {
		t.Fatalf("status = %q", got.Status)
	}
	if len(got.Records) != 2 || got.Records[0].Host != "mx.example.com" || got.Records[0].Priority != 10 {
		t.Fatalf("records = %#v", got.Records)
	}
}

func TestCheckMXNone(t *testing.T) {
	lookup := &mxLookup{answer: dnsbl.SyntheticMXAnswer(dnsbl.OutcomeNXDomain, nil, nil)}
	got := CheckMX(context.Background(), lookup, "example.com")
	if got.Status != models.MXStatusNone {
		t.Fatalf("status = %q", got.Status)
	}
}

func TestCheckMXNullMX(t *testing.T) {
	lookup := &mxLookup{answer: dnsbl.SyntheticMXAnswer(dnsbl.OutcomeOK, []*net.MX{{Host: ".", Pref: 0}}, nil)}
	got := CheckMX(context.Background(), lookup, "example.com")
	if got.Status != models.MXStatusNullMX {
		t.Fatalf("status = %q", got.Status)
	}
}

func TestCheckMXErrorOnTimeout(t *testing.T) {
	lookup := &mxLookup{answer: dnsbl.SyntheticMXAnswer(dnsbl.OutcomeTimeout, nil, context.DeadlineExceeded)}
	got := CheckMX(context.Background(), lookup, "example.com")
	if got.Status != models.MXStatusError {
		t.Fatalf("status = %q, want error not none", got.Status)
	}
}

func TestCheckMXErrorOnLookupError(t *testing.T) {
	lookup := &mxLookup{answer: dnsbl.SyntheticMXAnswer(dnsbl.OutcomeError, nil, errors.New("resolver down"))}
	got := CheckMX(context.Background(), lookup, "example.com")
	if got.Status != models.MXStatusError {
		t.Fatalf("status = %q", got.Status)
	}
}
