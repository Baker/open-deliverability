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
	CheckedAt time.Time             `json:"checked_at"`
	Status    string                `json:"status"`
	Label     string                `json:"label"`
	Detail    string                `json:"detail"`
	Names     []string              `json:"names,omitempty"`
	Confirmed string                `json:"confirmed,omitempty"`
	Forwards  []IPReverseDNSForward `json:"forwards,omitempty"`
	Truncated bool                  `json:"truncated,omitempty"`
}

func IPReverseDNSResultFrom(addr netip.Addr, got dnsbl.FCrDNSResult) IPReverseDNSResult {
	stored := IPReverseDNSResult{
		Status:    got.Status.String(),
		Names:     append([]string(nil), got.Names...),
		Confirmed: got.Confirmed,
		Truncated: got.Truncated,
		SkipKind:  got.SkipKind,
		Error:     got.ErrReason,
		Address:   addr.String(),
		Raw:       got,
	}
	for _, fwd := range got.Forwards {
		row := IPReverseDNSForward{Name: fwd.Name}
		for _, a := range fwd.Addrs {
			row.Addrs = append(row.Addrs, a.String())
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
	view := &ReverseDNSView{
		CheckedAt: row.CheckedAt,
		Status:    r.Status,
		Label:     reverseDNSLabel(r),
		Detail:    reverseDNSDetail(r),
		Names:     append([]string(nil), r.Names...),
		Confirmed: r.Confirmed,
		Truncated: r.Truncated,
	}
	if r.Status == string(dnsbl.FCrDNSMismatch) && len(r.Forwards) > 0 {
		view.Forwards = append([]IPReverseDNSForward(nil), r.Forwards...)
	}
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
		return "Could not check reverse DNS"
	case string(dnsbl.FCrDNSSkipped):
		return "Not checked: private or local IP"
	default:
		return "Reverse DNS status is unknown"
	}
}

func reverseDNSDetail(r IPReverseDNSResult) string {
	switch r.Status {
	case string(dnsbl.FCrDNSForwardConfirmed):
		if r.Confirmed != "" {
			return r.Confirmed
		}
		return "A PTR name forwards back to this IP."
	case string(dnsbl.FCrDNSMissing):
		return "No PTR record was published for this address."
	case string(dnsbl.FCrDNSMismatch):
		return mismatchExplanation(r)
	case string(dnsbl.FCrDNSError):
		if r.Error != "" {
			return r.Error
		}
		return "The DNS check failed. We'll retry on the next sweep."
	case string(dnsbl.FCrDNSSkipped):
		return skipExplanation(r.SkipKind)
	default:
		return ""
	}
}

func mismatchExplanation(r IPReverseDNSResult) string {
	ip := r.Address
	for _, fwd := range r.Forwards {
		if len(fwd.Addrs) == 0 {
			continue
		}
		joined := strings.Join(fwd.Addrs, ", ")
		return fmt.Sprintf("PTR points to %s, which resolves to %s, not %s", fwd.Name, joined, ip)
	}
	if len(r.Names) > 0 {
		return fmt.Sprintf("PTR names %s do not forward-confirm to %s.", strings.Join(r.Names, ", "), ip)
	}
	return "PTR names do not forward-confirm to this IP."
}

func skipExplanation(kind string) string {
	switch kind {
	case "private":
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
	default:
		return "This address is not checked on the public internet."
	}
}
