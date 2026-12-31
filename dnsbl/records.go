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

// MaxFCrDNSPTRForwardLookups is the maximum number of PTR names that receive
// forward A/AAAA lookups during forward-confirmed rDNS.
const MaxFCrDNSPTRForwardLookups = 10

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
	Outcome   Outcome `json:"outcome"`
	Err       error   `json:"-"`
	ErrReason string  `json:"error,omitempty"`
}

func (m lookupMeta) IsOK() bool       { return m.Outcome.IsOK() }
func (m lookupMeta) IsNXDomain() bool { return m.Outcome.IsNXDomain() }
func (m lookupMeta) IsNoData() bool   { return m.Outcome.IsNoData() }
func (m lookupMeta) IsTimeout() bool  { return m.Outcome.IsTimeout() }

type MXAnswer struct {
	lookupMeta
	Records []*net.MX
}

type TXTAnswer struct {
	lookupMeta
	Records []string
}

type PTRAnswer struct {
	lookupMeta
	Names []string
}

// PTRAnswerTimeout returns a PTR lookup answer that failed with a timeout (tests and dev fixtures).
func PTRAnswerTimeout(err error) PTRAnswer {
	if err == nil {
		err = context.DeadlineExceeded
	}
	return PTRAnswer{lookupMeta: lookupMetaFrom(OutcomeTimeout, err)}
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
		return MXAnswer{lookupMeta: lookupMetaFrom(OutcomeError, err)}
	}
	msg, err := r.timed(ctx, name, dns.TypeMX)
	outcome, wrapped := outcomeFromExchange(msg, dns.TypeMX, err)
	if outcome != OutcomeOK {
		return MXAnswer{lookupMeta: lookupMetaFrom(outcome, wrapped)}
	}
	return MXAnswer{lookupMeta: lookupMetaFrom(outcome, nil), Records: parseMX(msg)}
}

func (r RecordNet) LookupTXT(ctx context.Context, name string) TXTAnswer {
	if err := validateRecordQName(name); err != nil {
		return TXTAnswer{lookupMeta: lookupMetaFrom(OutcomeError, err)}
	}
	msg, err := r.timed(ctx, name, dns.TypeTXT)
	outcome, wrapped := outcomeFromExchange(msg, dns.TypeTXT, err)
	if outcome != OutcomeOK {
		return TXTAnswer{lookupMeta: lookupMetaFrom(outcome, wrapped)}
	}
	return TXTAnswer{lookupMeta: lookupMetaFrom(outcome, nil), Records: parseTXT(msg)}
}

func (r RecordNet) LookupPTR(ctx context.Context, addr netip.Addr) PTRAnswer {
	qname, err := ptrQName(addr)
	if err != nil {
		return PTRAnswer{lookupMeta: lookupMetaFrom(OutcomeError, err)}
	}
	msg, err := r.timed(ctx, qname, dns.TypePTR)
	outcome, wrapped := outcomeFromExchange(msg, dns.TypePTR, err)
	if outcome != OutcomeOK {
		return PTRAnswer{lookupMeta: lookupMetaFrom(outcome, wrapped)}
	}
	return PTRAnswer{lookupMeta: lookupMetaFrom(outcome, nil), Names: parsePTR(msg)}
}

func (r RecordNet) LookupA(ctx context.Context, name string) AAnswer {
	if err := validateRecordQName(name); err != nil {
		return AAnswer{lookupMeta: lookupMetaFrom(OutcomeError, err)}
	}
	msg, err := r.timed(ctx, name, dns.TypeA)
	outcome, wrapped := outcomeFromExchange(msg, dns.TypeA, err)
	if outcome != OutcomeOK {
		return AAnswer{lookupMeta: lookupMetaFrom(outcome, wrapped)}
	}
	return AAnswer{lookupMeta: lookupMetaFrom(outcome, nil), Addrs: parseA(msg)}
}

func (r RecordNet) LookupAAAA(ctx context.Context, name string) AAAAAnswer {
	if err := validateRecordQName(name); err != nil {
		return AAAAAnswer{lookupMeta: lookupMetaFrom(OutcomeError, err)}
	}
	msg, err := r.timed(ctx, name, dns.TypeAAAA)
	outcome, wrapped := outcomeFromExchange(msg, dns.TypeAAAA, err)
	if outcome != OutcomeOK {
		return AAAAAnswer{lookupMeta: lookupMetaFrom(outcome, wrapped)}
	}
	return AAAAAnswer{lookupMeta: lookupMetaFrom(outcome, nil), Addrs: parseAAAA(msg)}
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
	FCrDNSPartialNoMatch   FCrDNSStatus = "partial_no_match"
	FCrDNSError            FCrDNSStatus = "error"
	FCrDNSSkipped          FCrDNSStatus = "skipped"
)

func (s FCrDNSStatus) String() string { return string(s) }

// FCrDNSForwardLookup is the forward A/AAAA result for one PTR hostname.
type FCrDNSForwardLookup struct {
	Name      string       `json:"name"`
	Family    string       `json:"family,omitempty"` // "a" or "aaaa"
	Outcome   Outcome      `json:"outcome"`
	Addrs     []netip.Addr `json:"addrs,omitempty"`
	Err       error        `json:"-"`
	ErrReason string       `json:"error,omitempty"`
}

// FCrDNSResult holds PTR names, per-name forward lookups, and overall status.
type FCrDNSResult struct {
	Status           FCrDNSStatus          `json:"status"`
	Names            []string              `json:"names,omitempty"`
	Forwards         []FCrDNSForwardLookup `json:"forwards,omitempty"`
	Confirmed        string                `json:"confirmed,omitempty"`
	FailedStage      string                `json:"failed_stage,omitempty"`
	SkipKind         string                `json:"skip_kind,omitempty"`
	Truncated        bool                  `json:"truncated,omitempty"`
	AnyForwardErrors bool                  `json:"any_forward_errors,omitempty"`
	Err              error                 `json:"-"`
	ErrReason        string                `json:"error,omitempty"`
}

const fcrdnsTruncatedReason = "Only the first 10 PTR names were checked"

// FCrDNSTruncatedReason is the internal reason when more than ten PTR names exist and none forward-confirm.
func FCrDNSTruncatedReason() string { return fcrdnsTruncatedReason }

// PTRZone returns the PTR QNAME for addr (in-addr.arpa or ip6.arpa), matching RecordNet lookups.
func PTRZone(addr netip.Addr) (string, error) {
	return ptrQName(addr.Unmap())
}

// ForwardConfirmedReverseDNS looks up PTR for addr and checks that a returned name resolves back to addr.
func ForwardConfirmedReverseDNS(ctx context.Context, lookup RecordLookup, addr netip.Addr) FCrDNSResult {
	if kind, skip := fcrdnsSkipKind(addr); skip {
		return FCrDNSResult{Status: FCrDNSSkipped, SkipKind: kind}
	}
	addr = addr.Unmap()
	ptr := lookup.LookupPTR(ctx, addr)
	if ptrOutcomeFailed(ptr) {
		return FCrDNSResult{
			Status:      FCrDNSError,
			Names:       ptr.Names,
			FailedStage: "ptr",
			Err:         ptr.Err,
			ErrReason:   ClientDNSReason(ptr.Err),
		}
	}
	if ptr.IsNXDomain() || ptr.IsNoData() || len(ptr.Names) == 0 {
		return FCrDNSResult{Status: FCrDNSMissing}
	}
	names := append([]string(nil), ptr.Names...)
	var forwards []FCrDNSForwardLookup
	var confirmed string
	var anyLookupError bool
	truncated := len(names) > MaxFCrDNSPTRForwardLookups
	limit := len(names)
	if limit > MaxFCrDNSPTRForwardLookups {
		limit = MaxFCrDNSPTRForwardLookups
	}
	for _, name := range names[:limit] {
		if isRootPTRName(name) {
			forwards = append(forwards, FCrDNSForwardLookup{Name: name, Outcome: OutcomeOK})
			continue
		}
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
		return FCrDNSResult{
			Status: FCrDNSForwardConfirmed, Names: names, Forwards: forwards, Confirmed: confirmed,
			Truncated: truncated, AnyForwardErrors: anyLookupError,
		}
	}
	if anyLookupError {
		err := firstForwardError(forwards)
		reason := ClientDNSReason(err)
		if truncated && reason == "" {
			reason = fcrdnsTruncatedReason
		}
		return FCrDNSResult{
			Status:      FCrDNSError,
			Names:       names,
			Forwards:    forwards,
			FailedStage: "forward",
			Truncated:   truncated,
			Err:         err,
			ErrReason:   reason,
		}
	}
	if truncated {
		return FCrDNSResult{
			Status:    FCrDNSPartialNoMatch,
			Names:     names,
			Forwards:  forwards,
			Truncated: true,
		}
	}
	return FCrDNSResult{Status: FCrDNSMismatch, Names: names, Forwards: forwards}
}

func forwardLookup(ctx context.Context, lookup RecordLookup, addr netip.Addr, name string) FCrDNSForwardLookup {
	if addr.Is4() {
		ans := lookup.LookupA(ctx, name)
		return FCrDNSForwardLookup{
			Name:      name,
			Family:    "a",
			Outcome:   ans.Outcome,
			Addrs:     append([]netip.Addr(nil), ans.Addrs...),
			Err:       ans.Err,
			ErrReason: clientForwardErrReason(ans),
		}
	}
	ans := lookup.LookupAAAA(ctx, name)
	return FCrDNSForwardLookup{
		Name:      name,
		Family:    "aaaa",
		Outcome:   ans.Outcome,
		Addrs:     append([]netip.Addr(nil), ans.Addrs...),
		Err:       ans.Err,
		ErrReason: clientForwardErrReasonAAAA(ans),
	}
}

func clientForwardErrReason(ans AAnswer) string {
	if ans.ErrReason != "" {
		return ClientDNSReasonString(ans.ErrReason)
	}
	return ClientDNSReason(ans.Err)
}

func clientForwardErrReasonAAAA(ans AAAAAnswer) string {
	if ans.ErrReason != "" {
		return ClientDNSReasonString(ans.ErrReason)
	}
	return ClientDNSReason(ans.Err)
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

func isRootPTRName(name string) bool {
	return name == "" || name == "."
}

func isIPv4ThisNetwork(addr netip.Addr) bool {
	b := addr.As4()
	return b[0] == 0
}

func isIPv4Reserved(addr netip.Addr) bool {
	b := addr.As4()
	return b[0] >= 240
}

func isIPv4Broadcast(addr netip.Addr) bool {
	return addr == netip.MustParseAddr("255.255.255.255")
}

func isIPv4Documentation(addr netip.Addr) bool {
	b := addr.As4()
	switch {
	case b[0] == 192 && b[1] == 0 && b[2] == 2:
		return true
	case b[0] == 198 && b[1] == 51 && b[2] == 100:
		return true
	case b[0] == 203 && b[1] == 0 && b[2] == 113:
		return true
	default:
		return false
	}
}

func isIPv6Documentation(addr netip.Addr) bool {
	prefix, _ := netip.ParsePrefix("2001:db8::/32")
	return prefix.Contains(addr)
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
