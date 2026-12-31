package models

import (
	"time"

	"go.laravel.com/db"
)

const (
	MXStatusOK     = "ok"
	MXStatusNone   = "none"
	MXStatusNullMX = "null_mx"
	MXStatusError  = "error"

	MXNoneReasonNXDomain = "nxdomain"
	MXNoneReasonNoData   = "nodata"

	MXErrorReasonMixedNullMX   = "mixed_null_mx"
	MXErrorReasonInvalidNullMX = "invalid_null_mx"

	FallbackFamilyPresent   = "present"
	FallbackFamilyAbsent    = "absent"
	FallbackFamilyUnchecked = "unchecked"
)

type DNSHealthChecks struct {
	MX DNSHealthMX `json:"mx"`
}

type DNSHealthMXFallbackFamily struct {
	State string   `json:"state"`
	Addrs []string `json:"addrs,omitempty"`
}

type DNSHealthMXFallback struct {
	A    DNSHealthMXFallbackFamily `json:"a"`
	AAAA DNSHealthMXFallbackFamily `json:"aaaa"`
}

type DNSHealthMX struct {
	Status   string               `json:"status"`
	Reason   string               `json:"reason,omitempty"`
	Records  []DNSHealthMXHost    `json:"records,omitempty"`
	Fallback *DNSHealthMXFallback `json:"fallback,omitempty"`
}

type DNSHealthMXHost struct {
	Host     string `json:"host"`
	Priority uint16 `json:"priority"`
}

type DomainDNSHealth struct {
	ID                int64                    `json:"id"`
	MonitoredDomainID int64                    `json:"monitored_domain_id"`
	CheckedAt         time.Time                `json:"checked_at"`
	Checks            db.JSON[DNSHealthChecks] `json:"checks"`
	CreatedAt         time.Time                `json:"created_at"`
	UpdatedAt         time.Time                `json:"updated_at"`

	MonitoredDomain *MonitoredDomain `json:"monitored_domain,omitzero" model:"belongs_to"`
}

// DNSHealthView is the dns_health prop for the domain monitor page. Resolver error
// strings stay server-side only; never add them to this shape.
type DNSHealthView struct {
	CheckedAt time.Time       `json:"checked_at"`
	Checks    DNSHealthChecks `json:"checks"`
}

func mxReasonSafeForClient(reason string) bool {
	switch reason {
	case MXNoneReasonNXDomain, MXNoneReasonNoData,
		MXErrorReasonMixedNullMX, MXErrorReasonInvalidNullMX:
		return true
	default:
		return false
	}
}

func DNSHealthViewFrom(row *DomainDNSHealth) *DNSHealthView {
	if row == nil {
		return nil
	}
	mx := row.Checks.V.MX
	safe := DNSHealthMX{Status: mx.Status}
	if mxReasonSafeForClient(mx.Reason) {
		safe.Reason = mx.Reason
	}
	if mx.Fallback != nil {
		fb := *mx.Fallback
		safe.Fallback = &DNSHealthMXFallback{
			A:    fb.A,
			AAAA: fb.AAAA,
		}
	}
	if mx.Status == MXStatusOK && len(mx.Records) > 0 {
		safe.Records = mx.Records
	}
	return &DNSHealthView{
		CheckedAt: row.CheckedAt,
		Checks:    DNSHealthChecks{MX: safe},
	}
}
