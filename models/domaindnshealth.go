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
	MX  DNSHealthMX  `json:"mx"`
	SPF DNSHealthSPF `json:"spf"`
}

const (
	SPFStatusOK        = "ok"
	SPFStatusNone      = "none"
	SPFStatusUnchecked = "unchecked"
	SPFStatusPermError = "permerror"
	SPFStatusError     = "error"

	SPFPermReasonMultiple       = "multiple_spf"
	SPFPermReasonSyntax         = "syntax"
	SPFPermReasonTooManyLookups = "too_many_lookups"
	SPFPermReasonTooManyVoid    = "too_many_void_lookups"
	SPFPermReasonTooManyMXNames = "too_many_mx_names"
	SPFPermReasonIncludeLoop    = "include_loop"
	SPFPermReasonIncludeNoSPF   = "include_no_spf"

	SPFWarnPlusAll     = "plus_all"
	SPFWarnQuestionAll = "question_all"
	SPFWarnNoAll       = "no_all"
)

type DNSHealthSPFNode struct {
	Domain             string             `json:"domain"`
	Record             string             `json:"record,omitempty"`
	Term               string             `json:"term,omitempty"`
	IncludedFrom       string             `json:"included_from,omitempty"`
	LookupContribution int                `json:"lookup_contribution,omitempty"`
	CumulativeLookups  int                `json:"cumulative_lookups,omitempty"`
	ExceedsLookupLimit bool               `json:"exceeds_lookup_limit,omitempty"`
	Void               bool               `json:"void,omitempty"`
	MacroUnevaluated   bool               `json:"macro_unevaluated,omitempty"`
	Error              string             `json:"error,omitempty"`
	Children           []DNSHealthSPFNode `json:"children,omitempty"`
}

type DNSHealthSPF struct {
	Status      string            `json:"status"`
	Reason      string            `json:"reason,omitempty"`
	Record      string            `json:"record,omitempty"`
	Records     []string          `json:"records,omitempty"`
	Chain       *DNSHealthSPFNode `json:"chain,omitempty"`
	LookupCount int               `json:"lookup_count,omitempty"`
	VoidCount   int               `json:"void_count,omitempty"`
	Warnings    []string          `json:"warnings,omitempty"`
	LastGood    *DNSHealthSPFSnap `json:"last_good,omitempty"`
	LastGoodAt  *time.Time        `json:"last_good_at,omitempty"`
}

// DNSHealthSPFSnap holds displayable SPF fields from the last successful check.
type DNSHealthSPFSnap struct {
	Status      string            `json:"status"`
	Reason      string            `json:"reason,omitempty"`
	Record      string            `json:"record,omitempty"`
	Records     []string          `json:"records,omitempty"`
	Chain       *DNSHealthSPFNode `json:"chain,omitempty"`
	LookupCount int               `json:"lookup_count,omitempty"`
	VoidCount   int               `json:"void_count,omitempty"`
	Warnings    []string          `json:"warnings,omitempty"`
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
	Status     string               `json:"status"`
	Reason     string               `json:"reason,omitempty"`
	Records    []DNSHealthMXHost    `json:"records,omitempty"`
	Fallback   *DNSHealthMXFallback `json:"fallback,omitempty"`
	LastGood   *DNSHealthMXSnap     `json:"last_good,omitempty"`
	LastGoodAt *time.Time           `json:"last_good_at,omitempty"`
}

// DNSHealthMXSnap holds displayable MX fields from the last successful check.
type DNSHealthMXSnap struct {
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
	Stale     bool            `json:"stale,omitempty"`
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

func spfReasonSafeForClient(reason string) bool {
	switch reason {
	case SPFPermReasonMultiple, SPFPermReasonSyntax, SPFPermReasonTooManyLookups, SPFPermReasonTooManyVoid,
		SPFPermReasonTooManyMXNames, SPFPermReasonIncludeLoop, SPFPermReasonIncludeNoSPF:
		return true
	default:
		return false
	}
}

func spfWarningSafeForClient(w string) bool {
	switch w {
	case SPFWarnPlusAll, SPFWarnQuestionAll, SPFWarnNoAll:
		return true
	default:
		return false
	}
}

func dnsHealthSPFClient(spf DNSHealthSPF) DNSHealthSPF {
	status := spf.Status
	if status == "" {
		status = SPFStatusUnchecked
	}
	safe := DNSHealthSPF{Status: status}
	if spfReasonSafeForClient(spf.Reason) {
		safe.Reason = spf.Reason
	}
	if spf.Record != "" {
		safe.Record = spf.Record
	}
	if len(spf.Records) > 0 {
		safe.Records = append([]string(nil), spf.Records...)
	}
	if spf.Chain != nil {
		safe.Chain = spf.Chain
	}
	if spf.LookupCount > 0 {
		safe.LookupCount = spf.LookupCount
	}
	if spf.VoidCount > 0 {
		safe.VoidCount = spf.VoidCount
	}
	for _, w := range spf.Warnings {
		if spfWarningSafeForClient(w) {
			safe.Warnings = append(safe.Warnings, w)
		}
	}
	if spf.LastGood != nil {
		g := *spf.LastGood
		safe.LastGood = &g
	}
	if spf.LastGoodAt != nil {
		t := *spf.LastGoodAt
		safe.LastGoodAt = &t
	}
	return safe
}

func dnsHealthMXClient(mx DNSHealthMX) DNSHealthMX {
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
	if mx.LastGood != nil {
		g := *mx.LastGood
		safe.LastGood = &g
	}
	if mx.LastGoodAt != nil {
		t := *mx.LastGoodAt
		safe.LastGoodAt = &t
	}
	return safe
}

const DNSHealthStaleAfter = 90 * time.Minute

func DNSHealthViewFrom(row *DomainDNSHealth) *DNSHealthView {
	if row == nil {
		return nil
	}
	checked := row.CheckedAt
	stale := !checked.IsZero() && time.Since(checked) > DNSHealthStaleAfter
	return &DNSHealthView{
		CheckedAt: checked,
		Stale:     stale,
		Checks: DNSHealthChecks{
			MX:  dnsHealthMXClient(row.Checks.V.MX),
			SPF: dnsHealthSPFClient(row.Checks.V.SPF),
		},
	}
}

func mxIsSuccessful(mx DNSHealthMX) bool {
	return mx.Status != MXStatusError
}

func spfIsSuccessful(spf DNSHealthSPF) bool {
	return spf.Status != SPFStatusError
}

func mxSnapFrom(mx DNSHealthMX) DNSHealthMXSnap {
	return DNSHealthMXSnap{
		Status:   mx.Status,
		Reason:   mx.Reason,
		Records:  mx.Records,
		Fallback: mx.Fallback,
	}
}

func spfSnapFrom(spf DNSHealthSPF) DNSHealthSPFSnap {
	return DNSHealthSPFSnap{
		Status:      spf.Status,
		Reason:      spf.Reason,
		Record:      spf.Record,
		Records:     append([]string(nil), spf.Records...),
		Chain:       spf.Chain,
		LookupCount: spf.LookupCount,
		VoidCount:   spf.VoidCount,
		Warnings:    spf.Warnings,
	}
}

// MergeDNSHealthChecks carries last-good snapshots forward when a check fails.
func MergeDNSHealthChecks(prev DNSHealthChecks, prevCheckedAt time.Time, next DNSHealthChecks) DNSHealthChecks {
	next.MX = mergeMXLastGood(prev.MX, prevCheckedAt, next.MX)
	next.SPF = mergeSPFLastGood(prev.SPF, prevCheckedAt, next.SPF)
	return next
}

func mergeMXLastGood(prev DNSHealthMX, prevCheckedAt time.Time, mx DNSHealthMX) DNSHealthMX {
	if mx.Status == MXStatusError {
		if mxIsSuccessful(prev) {
			snap := mxSnapFrom(prev)
			mx.LastGood = &snap
			t := prevCheckedAt
			mx.LastGoodAt = &t
		} else if prev.LastGood != nil {
			mx.LastGood = prev.LastGood
			mx.LastGoodAt = prev.LastGoodAt
		}
	}
	return mx
}

func mergeSPFLastGood(prev DNSHealthSPF, prevCheckedAt time.Time, spf DNSHealthSPF) DNSHealthSPF {
	if spf.Status == SPFStatusError {
		if spfIsSuccessful(prev) {
			snap := spfSnapFrom(prev)
			spf.LastGood = &snap
			t := prevCheckedAt
			spf.LastGoodAt = &t
		} else if prev.LastGood != nil {
			spf.LastGood = prev.LastGood
			spf.LastGoodAt = prev.LastGoodAt
		}
	}
	return spf
}
