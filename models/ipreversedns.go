package models

import (
	"fmt"
	"net/netip"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/dnsbl"
)

type IPReverseDNSResult struct {
	Status           string                `json:"status"`
	Names            []string              `json:"names,omitempty"`
	Forwards         []IPReverseDNSForward `json:"forwards,omitempty"`
	Confirmed        string                `json:"confirmed,omitempty"`
	Truncated        bool                  `json:"truncated,omitempty"`
	SkipKind         string                `json:"skip_kind,omitempty"`
	Error            string                `json:"error,omitempty"`
	Address          string                `json:"address,omitempty"`
	AnyForwardErrors bool                  `json:"any_forward_errors,omitempty"`
	Raw              dnsbl.FCrDNSResult    `json:"-"`
}

type IPReverseDNSForward struct {
	Name    string   `json:"name"`
	Addrs   []string `json:"addrs,omitempty"`
	Outcome string   `json:"outcome,omitempty"`
	Error   string   `json:"error,omitempty"`
	Family  string   `json:"family,omitempty"`
}

type IPReverseDNS struct {
	ID            int64                       `json:"id"`
	MonitoredIPID int64                       `json:"monitored_ip_id" db:"monitored_ip_id"`
	CheckedAt     time.Time                   `json:"checked_at"`
	Result        db.JSON[IPReverseDNSResult] `json:"result"`
	CreatedAt     time.Time                   `json:"created_at"`
	UpdatedAt     time.Time                   `json:"updated_at"`

	MonitoredIP *MonitoredIP `json:"monitored_ip,omitzero" model:"belongs_to"`
}

// ReverseDNSView is the reverse_dns prop for the IP monitor page.
type ReverseDNSView struct {
	CheckedAt             time.Time           `json:"checked_at"`
	Status                string              `json:"status"`
	Label                 string              `json:"label"`
	Detail                string              `json:"detail"`
	PartialNote           string              `json:"partial_note,omitempty"`
	PartialSummary        string              `json:"partial_summary,omitempty"`
	PartialUncheckedHint  string              `json:"partial_unchecked_hint,omitempty"`
	PartialCheckedNames   []string            `json:"partial_checked_names,omitempty"`
	PartialUncheckedNames []string            `json:"partial_unchecked_names,omitempty"`
	PartialFooter         string              `json:"partial_footer,omitempty"`
	PtrCaveat             string              `json:"ptr_caveat,omitempty"`
	Names                 []string            `json:"names,omitempty"`
	Confirmed             string              `json:"confirmed,omitempty"`
	PtrLines              []ReverseDNSPtrLine `json:"ptr_lines,omitempty"`
	Truncated             bool                `json:"truncated,omitempty"`
}

type ReverseDNSPtrLine struct {
	Name   string `json:"name"`
	Detail string `json:"detail"`
}

const (
	reverseDNSDeliveryWarning      = "Some mailbox providers reject or spam-filter mail from IPs without matching reverse DNS."
	reverseDNSAskProvider          = "Ask your hosting or IP provider to set the PTR record for this IP to your mail hostname."
	reverseDNSMismatchAlternate    = "You can also update that hostname's A/AAAA record to point to this IP."
	reverseDNSSkippedAdvice        = "Monitor the public IP your mail actually leaves from."
	reverseDNSRetryAdvice          = " We'll retry on the next check, or choose Check now."
	reverseDNSPartialNoMatchDetail = "Only the first 10 PTR names were checked, and none resolves back to this IP. One of the unchecked names might still match. Check the unchecked names before changing DNS. If none of them resolves to this IP, ask your hosting or IP provider to set the PTR record for this IP to your mail hostname."
	reverseDNSPartialUncheckedHint = `The names under "We did not check" might still match this IP.`
	reverseDNSLegacyForwardMissing = "The result for this PTR name was not recorded. Choose Check now to refresh it."
)

func IPReverseDNSResultFrom(addr netip.Addr, got dnsbl.FCrDNSResult) IPReverseDNSResult {
	displayAddr := displayIPAddr(addr)
	errMsg := ""
	switch got.ErrReason {
	case "invalid IP address", "root_ptr":
		errMsg = got.ErrReason
	default:
		if isTruncatedReason(got.ErrReason) {
			errMsg = dnsbl.FCrDNSTruncatedReason()
		} else {
			errMsg = dnsbl.ClientDNSReasonString(got.ErrReason)
			if errMsg == "" {
				errMsg = dnsbl.ClientDNSReason(got.Err)
			}
		}
	}
	stored := IPReverseDNSResult{
		Status:           got.Status.String(),
		Names:            append([]string(nil), got.Names...),
		Confirmed:        got.Confirmed,
		Truncated:        got.Truncated,
		SkipKind:         got.SkipKind,
		Error:            errMsg,
		Address:          displayAddr,
		AnyForwardErrors: got.AnyForwardErrors,
		Raw:              got,
	}
	for _, fwd := range got.Forwards {
		row := IPReverseDNSForward{
			Name:    fwd.Name,
			Outcome: string(fwd.Outcome),
			Error:   sanitizeStoredDNSError(fwd.ErrReason),
			Family:  fwd.Family,
		}
		for _, a := range fwd.Addrs {
			row.Addrs = append(row.Addrs, displayIPAddr(a))
		}
		stored.Forwards = append(stored.Forwards, row)
	}
	return stored
}

func ReverseDNSViewFrom(row *IPReverseDNS) *ReverseDNSView {
	if row == nil {
		return nil
	}
	r := row.Result.V
	normalizeLegacyReverseDNSResult(&r)
	addr := parseStoredAddr(r.Address)
	view := &ReverseDNSView{
		CheckedAt: row.CheckedAt,
		Status:    r.Status,
		Label:     reverseDNSLabel(r),
		Detail:    reverseDNSDetail(r, addr),
		Names:     append([]string(nil), r.Names...),
		Confirmed: r.Confirmed,
		Truncated: r.Truncated,
	}
	if r.Truncated {
		checked, unchecked, footer := partialPTRParts(r.Names)
		if r.Status == string(dnsbl.FCrDNSPartialNoMatch) {
			footer = ""
		}
		view.PartialCheckedNames = checked
		view.PartialUncheckedNames = unchecked
		view.PartialFooter = footer
		view.PartialSummary = partialPTRSummary(r.Status, unchecked)
		if r.Status == string(dnsbl.FCrDNSPartialNoMatch) {
			view.PartialUncheckedHint = reverseDNSPartialUncheckedHint
		}
		view.PartialNote = partialPTRNoteCompat(view.PartialSummary, unchecked, footer)
	}
	if r.Status == string(dnsbl.FCrDNSForwardConfirmed) && r.AnyForwardErrors {
		view.PtrCaveat = "One or more PTR names couldn't be checked."
	}
	view.PtrLines = reverseDNSPtrLines(r, addr)
	return view
}

func reverseDNSLabel(r IPReverseDNSResult) string {
	switch r.Status {
	case string(dnsbl.FCrDNSForwardConfirmed):
		return "Reverse DNS confirmed"
	case string(dnsbl.FCrDNSMissing):
		return "No reverse DNS (PTR) record"
	case string(dnsbl.FCrDNSMismatch):
		return "Reverse DNS does not match this IP"
	case string(dnsbl.FCrDNSPartialNoMatch):
		return "No match in the first 10 PTR names"
	case string(dnsbl.FCrDNSError):
		return "Couldn't check reverse DNS"
	case string(dnsbl.FCrDNSSkipped):
		return "Not checked: not a public sending IP"
	default:
		return "Reverse DNS status is unknown"
	}
}

func reverseDNSDetail(r IPReverseDNSResult, addr netip.Addr) string {
	switch r.Status {
	case string(dnsbl.FCrDNSForwardConfirmed):
		host := heloHostname(r.Confirmed)
		return ensurePeriod(fmt.Sprintf(
			"This IP's PTR name resolves back to it (forward-confirmed reverse DNS). Use %s in your server's HELO/EHLO.",
			host,
		))
	case string(dnsbl.FCrDNSMissing):
		return ensurePeriod(reverseDNSDeliveryWarning) + " " + ensurePeriod(reverseDNSAskProvider)
	case string(dnsbl.FCrDNSMismatch):
		if rootOnlyPTR(r.Names) {
			return ensurePeriod(rootPTRDetail()) + " " + ensurePeriod(reverseDNSDeliveryWarning) + " " + ensurePeriod(reverseDNSAskProvider)
		}
		return ensurePeriod(reverseDNSDeliveryWarning) + " " + ensurePeriod(reverseDNSAskProvider) + " " + ensurePeriod(reverseDNSMismatchAlternate)
	case string(dnsbl.FCrDNSPartialNoMatch):
		return ensurePeriod(reverseDNSPartialNoMatchDetail)
	case string(dnsbl.FCrDNSError):
		msg := sanitizeStoredDNSError(r.Error)
		if isTruncatedReason(msg) {
			return ensurePeriod(msg)
		}
		if msg == "" {
			msg = "DNS lookup failed"
		}
		return ensurePeriod(msg) + reverseDNSRetryAdvice
	case string(dnsbl.FCrDNSSkipped):
		return skipDetail(r.SkipKind, addr)
	default:
		return ""
	}
}

func skipDetail(kind string, addr netip.Addr) string {
	return ensurePeriod(skipKindLine(kind, addr)) + " " + ensurePeriod(reverseDNSSkippedAdvice)
}

func normalizeLegacyReverseDNSResult(r *IPReverseDNSResult) {
	if r == nil {
		return
	}
	if r.Status == string(dnsbl.FCrDNSMismatch) && r.Truncated && r.Confirmed == "" &&
		len(r.Names) > dnsbl.MaxFCrDNSPTRForwardLookups {
		r.Status = string(dnsbl.FCrDNSPartialNoMatch)
	}
}

func skipKindLine(kind string, addr netip.Addr) string {
	if kind == "reserved" && dnsbl.IsIPv4Translated(addr) {
		kind = "non-public"
	}
	switch kind {
	case "private":
		return "This is a private address."
	case "loopback":
		return "This is a loopback address and can't send mail from here."
	case "link-local":
		return "This is a link-local address and can't send mail on the internet."
	case "cgnat":
		return "This is a carrier-grade NAT address and usually isn't your public sending IP."
	case "multicast":
		return "This is a multicast address, which can't send mail."
	case "unspecified":
		return "This address is unspecified and can't send mail."
	case "this-network":
		return `This address means "this network" and can't send mail.`
	case "reserved":
		return "This is a reserved address and can't send mail."
	case "non-public":
		return "This address isn't a public sending IP."
	case "broadcast":
		return "This is the broadcast address, which can't send mail."
	case "documentation":
		return "This is a documentation address and can't send mail on the public internet."
	case "benchmarking":
		return "This is a benchmarking address and isn't used for production mail."
	default:
		return "This address isn't a public sending IP."
	}
}

func reverseDNSPtrLines(r IPReverseDNSResult, monitor netip.Addr) []ReverseDNSPtrLine {
	forwards := enrichStoredForwards(r.Forwards, r.Raw.Forwards)
	if len(forwards) == 0 {
		if len(r.Names) == 0 {
			return nil
		}
		var lines []ReverseDNSPtrLine
		for _, name := range r.Names {
			if isRootPTRName(name) {
				lines = append(lines, ReverseDNSPtrLine{
					Name:   `"."`,
					Detail: ensurePeriod(rootPTRDetail()),
				})
			}
		}
		return lines
	}
	monitor = monitor.Unmap()
	lines := make([]ReverseDNSPtrLine, 0, len(forwards))
	for _, fwd := range forwards {
		name := fwd.Name
		if isRootPTRName(name) {
			lines = append(lines, ReverseDNSPtrLine{
				Name:   `"."`,
				Detail: ensurePeriod(rootPTRDetail()),
			})
			continue
		}
		lines = append(lines, ReverseDNSPtrLine{
			Name:   name,
			Detail: ptrForwardLine(fwd, monitor),
		})
	}
	return lines
}

func ptrForwardLine(fwd IPReverseDNSForward, monitor netip.Addr) string {
	name := strings.TrimSuffix(fwd.Name, ".")
	displayName := fwd.Name
	if fwd.Outcome == "" && len(fwd.Addrs) == 0 {
		return ensurePeriod(reverseDNSLegacyForwardMissing)
	}
	if forwardOutcomeFailed(fwd.Outcome) {
		msg := sanitizeStoredDNSError(fwd.Error)
		if msg == "" {
			msg = "DNS lookup failed"
		}
		return ensurePeriod(fmt.Sprintf("Couldn't look up %s. %s", name, msg))
	}
	if forwardOutcomeNoAddress(fwd) {
		if monitor.Is4() {
			return ensurePeriod(fmt.Sprintf("%s has no IPv4 (A) address.", displayName))
		}
		return ensurePeriod(fmt.Sprintf("%s has no IPv6 (AAAA) address.", displayName))
	}
	display := strings.Join(fwd.Addrs, ", ")
	for _, a := range fwd.Addrs {
		parsed, err := netip.ParseAddr(a)
		if err == nil && parsed.Unmap() == monitor {
			return ensurePeriod(fmt.Sprintf("%s resolves to %s, which matches this IP.", displayName, display))
		}
	}
	return ensurePeriod(fmt.Sprintf("%s resolves to %s, which does not match this IP.", displayName, display))
}

func forwardOutcomeFailed(outcome string) bool {
	return outcome == string(dnsbl.OutcomeError) || outcome == string(dnsbl.OutcomeTimeout)
}

func forwardOutcomeNoAddress(fwd IPReverseDNSForward) bool {
	if len(fwd.Addrs) > 0 {
		return false
	}
	switch fwd.Outcome {
	case string(dnsbl.OutcomeNoData), string(dnsbl.OutcomeNXDomain):
		return true
	case string(dnsbl.OutcomeOK):
		return len(fwd.Addrs) == 0
	default:
		return false
	}
}

func enrichStoredForwards(stored []IPReverseDNSForward, raw []dnsbl.FCrDNSForwardLookup) []IPReverseDNSForward {
	if len(stored) == 0 {
		return nil
	}
	out := append([]IPReverseDNSForward(nil), stored...)
	for i := range out {
		if out[i].Outcome != "" {
			out[i].Error = sanitizeStoredDNSError(out[i].Error)
			continue
		}
		if i < len(raw) {
			out[i].Outcome = string(raw[i].Outcome)
			out[i].Error = sanitizeStoredDNSError(raw[i].ErrReason)
			out[i].Family = raw[i].Family
		}
	}
	return out
}

func sanitizeStoredDNSError(msg string) string {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return ""
	}
	switch msg {
	case "invalid IP address":
		return msg
	default:
		if isTruncatedReason(msg) {
			return dnsbl.FCrDNSTruncatedReason()
		}
		if cleaned := dnsbl.ClientDNSReasonString(msg); cleaned != "" {
			return cleaned
		}
		return dnsbl.ClientDNSReasonString(strings.TrimPrefix(msg, "dns: "))
	}
}

func partialPTRParts(names []string) (checked, unchecked []string, footer string) {
	if len(names) <= dnsbl.MaxFCrDNSPTRForwardLookups {
		return nil, nil, ""
	}
	checked = append([]string(nil), names[:dnsbl.MaxFCrDNSPTRForwardLookups]...)
	unchecked = append([]string(nil), names[dnsbl.MaxFCrDNSPTRForwardLookups:]...)
	footer = "Check again after removing unused PTR records at your provider."
	return checked, unchecked, footer
}

func partialPTRSummary(status string, unchecked []string) string {
	extra := len(unchecked)
	switch status {
	case string(dnsbl.FCrDNSPartialNoMatch):
		if extra == 1 {
			return "1 more name was not checked."
		}
		if extra > 1 {
			return fmt.Sprintf("%d more names were not checked.", extra)
		}
		return ""
	case string(dnsbl.FCrDNSForwardConfirmed):
		if extra == 1 {
			return "We checked the first 10 PTR names; one resolves back to this IP. 1 more name was not checked."
		}
		if extra > 1 {
			return fmt.Sprintf("We checked the first 10 PTR names; one resolves back to this IP. %d more names were not checked.", extra)
		}
		return "We checked the first 10 PTR names; one resolves back to this IP."
	default:
		return ""
	}
}

func partialPTRNoteCompat(summary string, unchecked []string, footer string) string {
	if summary == "" {
		return ""
	}
	parts := []string{summary}
	if len(unchecked) > 0 {
		parts = append(parts, "We did not check: "+strings.Join(unchecked, ", "))
	}
	if footer != "" {
		parts = append(parts, footer)
	}
	return ensurePeriod(strings.Join(parts, " "))
}

func isTruncatedReason(msg string) bool {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return false
	}
	return strings.EqualFold(msg, dnsbl.FCrDNSTruncatedReason())
}

func rootPTRDetail() string {
	return `The PTR record points to the DNS root ("."), which isn't a hostname.`
}

func rootOnlyPTR(names []string) bool {
	if len(names) == 0 {
		return false
	}
	for _, name := range names {
		if !isRootPTRName(name) {
			return false
		}
	}
	return true
}

func heloHostname(confirmed string) string {
	s := strings.TrimSpace(confirmed)
	s = strings.TrimSuffix(s, ".")
	if s == "" {
		return "this hostname"
	}
	return s
}

func isRootPTRName(name string) bool {
	return name == "" || name == "."
}

func displayIPAddr(addr netip.Addr) string {
	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String()
	}
	return addr.String()
}

func parseStoredAddr(s string) netip.Addr {
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Addr{}
	}
	return addr.Unmap()
}

func ensurePeriod(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	if strings.HasSuffix(s, ".") {
		return s
	}
	return s + "."
}
