package dnsbl

import (
	"context"
	"net"
	"net/netip"
	"strings"
	"time"

	"github.com/miekg/dns"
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
	exchange func(context.Context, string, uint16) (*dns.Msg, error)
}

func (r RecordNet) LookupMX(ctx context.Context, name string) MXAnswer {
	if err := validateRecordQName(name); err != nil {
		return MXAnswer{lookupMeta: lookupMeta{Outcome: OutcomeError, Err: err}}
	}
	msg, err := r.timed(ctx, name, dns.TypeMX)
	outcome, wrapped := outcomeFromExchange(msg, err)
	if outcome != OutcomeOK {
		return MXAnswer{lookupMeta: lookupMeta{Outcome: outcome, Err: wrapped}}
	}
	return MXAnswer{lookupMeta: lookupMeta{Outcome: outcome}, Records: parseMX(msg)}
}

func (r RecordNet) LookupTXT(ctx context.Context, name string) TXTAnswer {
	if err := validateRecordQName(name); err != nil {
		return TXTAnswer{lookupMeta: lookupMeta{Outcome: OutcomeError, Err: err}}
	}
	msg, err := r.timed(ctx, name, dns.TypeTXT)
	outcome, wrapped := outcomeFromExchange(msg, err)
	if outcome != OutcomeOK {
		return TXTAnswer{lookupMeta: lookupMeta{Outcome: outcome, Err: wrapped}}
	}
	return TXTAnswer{lookupMeta: lookupMeta{Outcome: outcome}, Records: parseTXT(msg)}
}

func (r RecordNet) LookupPTR(ctx context.Context, addr netip.Addr) PTRAnswer {
	qname, err := ptrQName(addr)
	if err != nil {
		return PTRAnswer{lookupMeta: lookupMeta{Outcome: OutcomeError, Err: err}}
	}
	msg, err := r.timed(ctx, qname, dns.TypePTR)
	outcome, wrapped := outcomeFromExchange(msg, err)
	if outcome != OutcomeOK {
		return PTRAnswer{lookupMeta: lookupMeta{Outcome: outcome, Err: wrapped}}
	}
	return PTRAnswer{lookupMeta: lookupMeta{Outcome: outcome}, Names: parsePTR(msg)}
}

func (r RecordNet) LookupA(ctx context.Context, name string) AAnswer {
	if err := validateRecordQName(name); err != nil {
		return AAnswer{lookupMeta: lookupMeta{Outcome: OutcomeError, Err: err}}
	}
	msg, err := r.timed(ctx, name, dns.TypeA)
	outcome, wrapped := outcomeFromExchange(msg, err)
	if outcome != OutcomeOK {
		return AAnswer{lookupMeta: lookupMeta{Outcome: outcome, Err: wrapped}}
	}
	return AAnswer{lookupMeta: lookupMeta{Outcome: outcome}, Addrs: parseA(msg)}
}

func (r RecordNet) LookupAAAA(ctx context.Context, name string) AAAAAnswer {
	if err := validateRecordQName(name); err != nil {
		return AAAAAnswer{lookupMeta: lookupMeta{Outcome: OutcomeError, Err: err}}
	}
	msg, err := r.timed(ctx, name, dns.TypeAAAA)
	outcome, wrapped := outcomeFromExchange(msg, err)
	if outcome != OutcomeOK {
		return AAAAAnswer{lookupMeta: lookupMeta{Outcome: outcome, Err: wrapped}}
	}
	return AAAAAnswer{lookupMeta: lookupMeta{Outcome: outcome}, Addrs: parseAAAA(msg)}
}

func (r RecordNet) timed(ctx context.Context, qname string, qtype uint16) (*dns.Msg, error) {
	ctx, cancel := context.WithTimeout(ctx, recordLookupTimeout)
	defer cancel()
	exchange := r.exchange
	if exchange == nil {
		exchange = exchangeRecord
	}
	return exchange(ctx, qname, qtype)
}

func parseMX(msg *dns.Msg) []*net.MX {
	var out []*net.MX
	for _, rr := range msg.Answer {
		mx, ok := rr.(*dns.MX)
		if !ok {
			continue
		}
		host := mx.Mx
		if !strings.HasSuffix(host, ".") {
			host += "."
		}
		out = append(out, &net.MX{Host: host, Pref: mx.Preference})
	}
	return out
}

func parseTXT(msg *dns.Msg) []string {
	var out []string
	for _, rr := range msg.Answer {
		txt, ok := rr.(*dns.TXT)
		if !ok {
			continue
		}
		out = append(out, strings.Join(txt.Txt, ""))
	}
	return out
}

func parsePTR(msg *dns.Msg) []string {
	var out []string
	for _, rr := range msg.Answer {
		ptr, ok := rr.(*dns.PTR)
		if !ok {
			continue
		}
		out = append(out, strings.TrimSuffix(ptr.Ptr, "."))
	}
	return out
}

func parseA(msg *dns.Msg) []netip.Addr {
	var out []netip.Addr
	for _, rr := range msg.Answer {
		a, ok := rr.(*dns.A)
		if !ok {
			continue
		}
		addr, ok := netip.AddrFromSlice(a.A)
		if ok {
			out = append(out, addr)
		}
	}
	return out
}

func parseAAAA(msg *dns.Msg) []netip.Addr {
	var out []netip.Addr
	for _, rr := range msg.Answer {
		aaaa, ok := rr.(*dns.AAAA)
		if !ok {
			continue
		}
		addr, ok := netip.AddrFromSlice(aaaa.AAAA)
		if ok {
			out = append(out, addr)
		}
	}
	return out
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

// FCrDNSForwardLookup is the forward A/AAAA result for one PTR hostname.
type FCrDNSForwardLookup struct {
	Name    string
	Outcome Outcome
	Addrs   []netip.Addr
	Err     error
}

// FCrDNSResult holds PTR names, per-name forward lookups, and overall status.
type FCrDNSResult struct {
	Status      FCrDNSStatus
	Names       []string
	Forwards    []FCrDNSForwardLookup
	Confirmed   string
	FailedStage string
	Err         error
}

// ForwardConfirmedReverseDNS looks up PTR for addr and checks that a returned name resolves back to addr.
func ForwardConfirmedReverseDNS(ctx context.Context, lookup RecordLookup, addr netip.Addr) FCrDNSResult {
	addr = addr.Unmap()
	if skipFCrDNS(addr) {
		return FCrDNSResult{Status: FCrDNSSkipped}
	}
	ptr := lookup.LookupPTR(ctx, addr)
	if ptrOutcomeFailed(ptr) {
		return FCrDNSResult{
			Status:      FCrDNSError,
			Names:       ptr.Names,
			FailedStage: "ptr",
			Err:         ptr.Err,
		}
	}
	if ptr.IsNXDomain() || ptr.IsNoData() || len(ptr.Names) == 0 {
		return FCrDNSResult{Status: FCrDNSMissing}
	}
	names := append([]string(nil), ptr.Names...)
	var forwards []FCrDNSForwardLookup
	var confirmed string
	var anyLookupError bool
	for _, name := range names {
		fwd := forwardLookup(ctx, lookup, addr, name)
		forwards = append(forwards, fwd)
		if forwardOutcomeFailed(fwd) {
			anyLookupError = true
		}
		if confirmed == "" && addrIn(fwd.Addrs, addr) && !forwardOutcomeFailed(fwd) {
			confirmed = name
		}
	}
	if confirmed != "" {
		return FCrDNSResult{Status: FCrDNSForwardConfirmed, Names: names, Forwards: forwards, Confirmed: confirmed}
	}
	if anyLookupError {
		return FCrDNSResult{
			Status:      FCrDNSError,
			Names:       names,
			Forwards:    forwards,
			FailedStage: "forward",
			Err:         firstForwardError(forwards),
		}
	}
	return FCrDNSResult{Status: FCrDNSMismatch, Names: names, Forwards: forwards}
}

func forwardLookup(ctx context.Context, lookup RecordLookup, addr netip.Addr, name string) FCrDNSForwardLookup {
	if addr.Is6() {
		ans := lookup.LookupAAAA(ctx, name)
		return FCrDNSForwardLookup{Name: name, Outcome: ans.Outcome, Addrs: append([]netip.Addr(nil), ans.Addrs...), Err: ans.Err}
	}
	ans := lookup.LookupA(ctx, name)
	return FCrDNSForwardLookup{Name: name, Outcome: ans.Outcome, Addrs: append([]netip.Addr(nil), ans.Addrs...), Err: ans.Err}
}

func forwardOutcomeFailed(fwd FCrDNSForwardLookup) bool {
	return fwd.IsTimeout() || fwd.Outcome == OutcomeError
}

func (f FCrDNSForwardLookup) IsTimeout() bool { return f.Outcome.IsTimeout() }

func ptrOutcomeFailed(ptr PTRAnswer) bool {
	return ptr.IsTimeout() || ptr.Outcome == OutcomeError
}

func firstForwardError(forwards []FCrDNSForwardLookup) error {
	for _, fwd := range forwards {
		if forwardOutcomeFailed(fwd) && fwd.Err != nil {
			return fwd.Err
		}
	}
	return nil
}

func skipFCrDNS(addr netip.Addr) bool {
	if !addr.IsValid() || addr.IsUnspecified() {
		return true
	}
	if addr.IsPrivate() || addr.IsLoopback() || addr.IsLinkLocalUnicast() || addr.IsMulticast() {
		return true
	}
	if addr.Is4() && isCGNAT(addr) {
		return true
	}
	return false
}

func isCGNAT(addr netip.Addr) bool {
	if !addr.Is4() {
		return false
	}
	b := addr.As4()
	return b[0] == 100 && b[1] >= 64 && b[1] <= 127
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
