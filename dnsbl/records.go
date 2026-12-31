package dnsbl

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"time"
)

const recordLookupTimeout = 4 * time.Second

// Outcome classifies a DNS lookup result beyond a simple error/nil split.
type Outcome string

const (
	OutcomeOK       Outcome = "ok"
	OutcomeNXDomain Outcome = "nxdomain"
	OutcomeNoData   Outcome = "nodata"
	OutcomeTimeout  Outcome = "timeout"
	OutcomeError    Outcome = "error"
)

func (o Outcome) IsOK() bool       { return o == OutcomeOK }
func (o Outcome) IsNXDomain() bool { return o == OutcomeNXDomain }
func (o Outcome) IsNoData() bool   { return o == OutcomeNoData }
func (o Outcome) IsTimeout() bool  { return o == OutcomeTimeout }

// RecordLookup performs MX, TXT, PTR, A, and AAAA lookups through the uplink resolver.
type RecordLookup interface {
	LookupMX(ctx context.Context, name string) MXAnswer
	LookupTXT(ctx context.Context, name string) TXTAnswer
	LookupPTR(ctx context.Context, addr netip.Addr) PTRAnswer
	LookupA(ctx context.Context, name string) AAnswer
	LookupAAAA(ctx context.Context, name string) AAAAAnswer
}

type lookupMeta struct {
	Outcome Outcome
	Err     error
}

func (m lookupMeta) IsOK() bool       { return m.Outcome.IsOK() }
func (m lookupMeta) IsNXDomain() bool { return m.Outcome.IsNXDomain() }
func (m lookupMeta) IsNoData() bool   { return m.Outcome.IsNoData() }
func (m lookupMeta) IsTimeout() bool  { return m.Outcome.IsTimeout() }

type MXAnswer struct {
	lookupMeta
	Records []*net.MX
}

// SyntheticMXAnswer builds an MX lookup result for tests and diagnostics.
func SyntheticMXAnswer(outcome Outcome, records []*net.MX, err error) MXAnswer {
	return MXAnswer{lookupMeta: lookupMeta{Outcome: outcome, Err: err}, Records: records}
}

type TXTAnswer struct {
	lookupMeta
	Records []string
}

type PTRAnswer struct {
	lookupMeta
	Names []string
}

type AAnswer struct {
	lookupMeta
	Addrs []netip.Addr
}

type AAAAAnswer struct {
	lookupMeta
	Addrs []netip.Addr
}

// RecordNet looks up DNS records through the same uplink nameserver selection as Net.
type RecordNet struct {
	lookupMX   func(context.Context, *net.Resolver, string) ([]*net.MX, error)
	lookupTXT  func(context.Context, *net.Resolver, string) ([]string, error)
	lookupPTR  func(context.Context, *net.Resolver, string) ([]string, error)
	lookupA    func(context.Context, *net.Resolver, string) ([]netip.Addr, error)
	lookupAAAA func(context.Context, *net.Resolver, string) ([]netip.Addr, error)
}

func (r RecordNet) LookupMX(ctx context.Context, name string) MXAnswer {
	lookup := r.lookupMX
	if lookup == nil {
		lookup = lookupMXUplink
	}
	records, err := r.timed(ctx, func(ctx context.Context, resolver *net.Resolver) ([]*net.MX, error) {
		return lookup(ctx, resolver, fqdn(name))
	})
	outcome, wrapped := classifyLookup(err, len(records))
	return MXAnswer{lookupMeta: lookupMeta{Outcome: outcome, Err: wrapped}, Records: records}
}

func (r RecordNet) LookupTXT(ctx context.Context, name string) TXTAnswer {
	lookup := r.lookupTXT
	if lookup == nil {
		lookup = lookupTXTUplink
	}
	records, err := r.timed(ctx, func(ctx context.Context, resolver *net.Resolver) ([]string, error) {
		return lookup(ctx, resolver, fqdn(name))
	})
	outcome, wrapped := classifyLookup(err, len(records))
	return TXTAnswer{lookupMeta: lookupMeta{Outcome: outcome, Err: wrapped}, Records: records}
}

func (r RecordNet) LookupPTR(ctx context.Context, addr netip.Addr) PTRAnswer {
	lookup := r.lookupPTR
	if lookup == nil {
		lookup = lookupPTRUplink
	}
	names, err := r.timed(ctx, func(ctx context.Context, resolver *net.Resolver) ([]string, error) {
		return lookup(ctx, resolver, addr.String())
	})
	outcome, wrapped := classifyLookup(err, len(names))
	return PTRAnswer{lookupMeta: lookupMeta{Outcome: outcome, Err: wrapped}, Names: names}
}

func (r RecordNet) LookupA(ctx context.Context, name string) AAnswer {
	lookup := r.lookupA
	if lookup == nil {
		lookup = lookupAUplink
	}
	addrs, err := r.timed(ctx, func(ctx context.Context, resolver *net.Resolver) ([]netip.Addr, error) {
		return lookup(ctx, resolver, fqdn(name))
	})
	outcome, wrapped := classifyLookup(err, len(addrs))
	return AAnswer{lookupMeta: lookupMeta{Outcome: outcome, Err: wrapped}, Addrs: addrs}
}

func (r RecordNet) LookupAAAA(ctx context.Context, name string) AAAAAnswer {
	lookup := r.lookupAAAA
	if lookup == nil {
		lookup = lookupAAAAUplink
	}
	addrs, err := r.timed(ctx, func(ctx context.Context, resolver *net.Resolver) ([]netip.Addr, error) {
		return lookup(ctx, resolver, fqdn(name))
	})
	outcome, wrapped := classifyLookup(err, len(addrs))
	return AAAAAnswer{lookupMeta: lookupMeta{Outcome: outcome, Err: wrapped}, Addrs: addrs}
}

func (r RecordNet) timed[T any](ctx context.Context, lookup func(context.Context, *net.Resolver) (T, error)) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, recordLookupTimeout)
	defer cancel()
	resolver, servers := uplinkResolver()
	result, err := lookup(ctx, resolver)
	var zero T
	if err == nil {
		return result, nil
	}
	return zero, nameUplink(err, servers)
}

func classifyLookup(err error, count int) (Outcome, error) {
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return OutcomeTimeout, err
		}
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) {
			if dnsErr.IsTimeout {
				return OutcomeTimeout, err
			}
			if dnsErr.IsNotFound {
				return OutcomeNXDomain, err
			}
		}
		return OutcomeError, err
	}
	if count == 0 {
		return OutcomeNoData, nil
	}
	return OutcomeOK, nil
}

func fqdn(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "."
	}
	if !strings.HasSuffix(name, ".") {
		name += "."
	}
	return name
}

func lookupMXUplink(ctx context.Context, resolver *net.Resolver, name string) ([]*net.MX, error) {
	return resolver.LookupMX(ctx, name)
}

func lookupTXTUplink(ctx context.Context, resolver *net.Resolver, name string) ([]string, error) {
	return resolver.LookupTXT(ctx, name)
}

func lookupPTRUplink(ctx context.Context, resolver *net.Resolver, addr string) ([]string, error) {
	return resolver.LookupAddr(ctx, addr)
}

func lookupAUplink(ctx context.Context, resolver *net.Resolver, name string) ([]netip.Addr, error) {
	return resolver.LookupNetIP(ctx, "ip4", name)
}

func lookupAAAAUplink(ctx context.Context, resolver *net.Resolver, name string) ([]netip.Addr, error) {
	return resolver.LookupNetIP(ctx, "ip6", name)
}

// FCrDNSStatus is the outcome of forward-confirmed reverse DNS for a public IP.
type FCrDNSStatus string

const (
	FCrDNSForwardConfirmed FCrDNSStatus = "forward_confirmed"
	FCrDNSMissing          FCrDNSStatus = "missing"
	FCrDNSMismatch         FCrDNSStatus = "mismatch"
	FCrDNSError            FCrDNSStatus = "error"
	FCrDNSSkipped          FCrDNSStatus = "skipped"
)

func (s FCrDNSStatus) String() string { return string(s) }

// FCrDNSResult holds PTR names and a single forward-confirmation status.
type FCrDNSResult struct {
	Status FCrDNSStatus
	Names  []string
	Err    error
}

// ForwardConfirmedReverseDNS looks up PTR for addr and checks that a returned name resolves back to addr.
func ForwardConfirmedReverseDNS(ctx context.Context, lookup RecordLookup, addr netip.Addr) FCrDNSResult {
	addr = addr.Unmap()
	if skipFCrDNS(addr) {
		return FCrDNSResult{Status: FCrDNSSkipped}
	}
	ptr := lookup.LookupPTR(ctx, addr)
	if ptr.IsTimeout() || ptrOutcomeIsFailure(ptr) {
		return FCrDNSResult{Status: FCrDNSError, Names: ptr.Names, Err: ptr.Err}
	}
	if ptr.IsNXDomain() || ptr.IsNoData() || len(ptr.Names) == 0 {
		return FCrDNSResult{Status: FCrDNSMissing}
	}
	names := append([]string(nil), ptr.Names...)
	for _, name := range names {
		if addr.Is6() {
			forward := lookup.LookupAAAA(ctx, name)
			if forward.IsTimeout() || forward.Outcome == OutcomeError {
				return FCrDNSResult{Status: FCrDNSError, Names: names, Err: forward.Err}
			}
			if addrIn(forward.Addrs, addr) {
				return FCrDNSResult{Status: FCrDNSForwardConfirmed, Names: names}
			}
			continue
		}
		forward := lookup.LookupA(ctx, name)
		if forward.IsTimeout() || forward.Outcome == OutcomeError {
			return FCrDNSResult{Status: FCrDNSError, Names: names, Err: forward.Err}
		}
		if addrIn(forward.Addrs, addr) {
			return FCrDNSResult{Status: FCrDNSForwardConfirmed, Names: names}
		}
	}
	return FCrDNSResult{Status: FCrDNSMismatch, Names: names}
}

func skipFCrDNS(addr netip.Addr) bool {
	return addr.IsPrivate() || addr.IsLoopback()
}

func ptrOutcomeIsFailure(ptr PTRAnswer) bool {
	return ptr.Outcome == OutcomeError
}

func addrIn(addrs []netip.Addr, target netip.Addr) bool {
	target = target.Unmap()
	for _, addr := range addrs {
		if addr.Unmap() == target {
			return true
		}
	}
	return false
}
