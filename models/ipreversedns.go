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
	Status    string                `json:"status"`
	Names     []string              `json:"names,omitempty"`
	Forwards  []IPReverseDNSForward `json:"forwards,omitempty"`
	Confirmed string                `json:"confirmed,omitempty"`
	Truncated bool                  `json:"truncated,omitempty"`
	SkipKind  string                `json:"skip_kind,omitempty"`
	Error     string                `json:"error,omitempty"`
	Address   string                `json:"address,omitempty"`
	Raw       dnsbl.FCrDNSResult    `json:"-"`
}

type IPReverseDNSForward struct {
	Name  string   `json:"name"`
	Addrs []string `json:"addrs,omitempty"`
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
	CheckedAt   time.Time           `json:"checked_at"`
	Status      string              `json:"status"`
	Label       string              `json:"label"`
	Detail      string              `json:"detail"`
	PartialNote string              `json:"partial_note,omitempty"`
	Names       []string            `json:"names,omitempty"`
	Confirmed   string              `json:"confirmed,omitempty"`
	PtrLines    []ReverseDNSPtrLine `json:"ptr_lines,omitempty"`
	Truncated   bool                `json:"truncated,omitempty"`
}

type ReverseDNSPtrLine struct {
	Name   string `json:"name"`
	Detail string `json:"detail"`
}

const (
	reverseDNSProviderAdvice = "Some mailbox providers reject or spam-filter mail from IPs without matching reverse DNS. Ask your hosting or IP provider to set the PTR record for this IP to your mail hostname, or update that hostname's A/AAAA record to point to this IP."
	reverseDNSForwardAdvice  = "This IP's PTR name resolves back to it (forward-confirmed reverse DNS). Use this hostname in your server's HELO/EHLO."
	reverseDNSSkippedAdvice  = "Monitor the public IP your mail actually leaves from."
	reverseDNSRetryAdvice    = " We'll retry on the next check, or choose Check now."
)

func IPReverseDNSResultFrom(addr netip.Addr, got dnsbl.FCrDNSResult) IPReverseDNSResult {
	displayAddr := displayIPAddr(addr)
	errMsg := ""
	switch got.ErrReason {
	case "invalid IP address", "root_ptr", dnsbl.FCrDNSTruncatedReason():
		errMsg = got.ErrReason
	default:
		errMsg = dnsbl.ClientDNSReasonString(got.ErrReason)
		if errMsg == "" {
			errMsg = dnsbl.ClientDNSReason(got.Err)
		}
	}
	stored := IPReverseDNSResult{
		Status:    got.Status.String(),
		Names:     append([]string(nil), got.Names...),
		Confirmed: got.Confirmed,
		Truncated: got.Truncated,
		SkipKind:  got.SkipKind,
		Error:     errMsg,
		Address:   displayAddr,
		Raw:       got,
	}
	for _, fwd := range got.Forwards {
		row := IPReverseDNSForward{Name: fwd.Name}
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
		view.PartialNote = partialPTRNote(r.Names)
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
	case string(dnsbl.FCrDNSError):
		return "Couldn't check reverse DNS"
	case string(dnsbl.FCrDNSSkipped):
		return "Not checked: private or local IP"
	default:
		return "Reverse DNS status is unknown"
	}
}

func reverseDNSDetail(r IPReverseDNSResult, addr netip.Addr) string {
	switch r.Status {
	case string(dnsbl.FCrDNSForwardConfirmed):
		return ensurePeriod(reverseDNSForwardAdvice)
	case string(dnsbl.FCrDNSMissing), string(dnsbl.FCrDNSMismatch):
		if hasRootPTR(r.Names) || r.Error == "root_ptr" {
			return ensurePeriod(rootPTRDetail())
		}
		return ensurePeriod(reverseDNSProviderAdvice)
	case string(dnsbl.FCrDNSError):
		msg := r.Error
		if msg == dnsbl.FCrDNSTruncatedReason() {
			return ensurePeriod(msg) + reverseDNSRetryAdvice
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
	return ensurePeriod(reverseDNSSkippedAdvice) + " " + ensurePeriod(skipKindLine(kind, addr))
}

func skipKindLine(kind string, addr netip.Addr) string {
	switch kind {
	case "private":
		if addr.Is6() {
			return "This is a private address."
		}
		return "This is a private (RFC 1918) address."
	case "loopback":
		return "This is a loopback address."
	case "link-local":
		return "This is a link-local address."
	case "cgnat":
		return "This is a carrier-grade NAT address."
	case "multicast":
		return "This is a multicast address."
	case "unspecified":
		return "This address is unspecified."
	case "this-network":
		return "This is a this-network (0.0.0.0/8) address."
	case "reserved":
		return "This is a reserved address."
	case "broadcast":
		return "This is the limited-broadcast address."
	case "documentation":
		return "This is a documentation address."
	default:
		return "This address is not checked on the public internet."
	}
}

func reverseDNSPtrLines(r IPReverseDNSResult, monitor netip.Addr) []ReverseDNSPtrLine {
	if len(r.Forwards) == 0 {
		return nil
	}
	monitor = monitor.Unmap()
	lines := make([]ReverseDNSPtrLine, 0, len(r.Forwards))
	for _, fwd := range r.Forwards {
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
			Detail: ptrForwardLine(name, fwd.Addrs, monitor),
		})
	}
	return lines
}

func ptrForwardLine(name string, addrs []string, monitor netip.Addr) string {
	if len(addrs) == 0 {
		return ensurePeriod(fmt.Sprintf("%s does not resolve to any address.", name))
	}
	display := strings.Join(addrs, ", ")
	for _, a := range addrs {
		parsed, err := netip.ParseAddr(a)
		if err == nil && parsed.Unmap() == monitor {
			return ensurePeriod(fmt.Sprintf("%s resolves to %s, which matches this IP.", name, display))
		}
	}
	return ensurePeriod(fmt.Sprintf("%s resolves to %s, which does not match this IP.", name, display))
}

func partialPTRNote(names []string) string {
	if len(names) <= dnsbl.MaxFCrDNSPTRForwardLookups {
		return ""
	}
	checked := names[:dnsbl.MaxFCrDNSPTRForwardLookups]
	unchecked := names[dnsbl.MaxFCrDNSPTRForwardLookups:]
	return ensurePeriod(fmt.Sprintf(
		"We checked these PTR names: %s. We did not check: %s. Ask your IP provider to remove unused PTR records so only your sending hostnames remain.",
		strings.Join(checked, ", "),
		strings.Join(unchecked, ", "),
	))
}

func rootPTRDetail() string {
	return `The PTR record points to the DNS root ("."), which isn't a hostname.`
}

func hasRootPTR(names []string) bool {
	for _, name := range names {
		if isRootPTRName(name) {
			return true
		}
	}
	return false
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
