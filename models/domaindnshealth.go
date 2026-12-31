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
	MX    DNSHealthMX    `json:"mx"`
	SPF   DNSHealthSPF   `json:"spf"`
	DMARC DNSHealthDMARC `json:"dmarc"`
}

const (
	DMARCStatusUnchecked = "unchecked"

	DMARCStatusOK                   = "ok"
	DMARCStatusNone                 = "none"
	DMARCStatusSubdomainNotEnforced = "subdomain_not_enforced"
	DMARCStatusMissing              = "missing"
	DMARCStatusMultiple             = "multiple"
	DMARCStatusInvalid              = "invalid"
	DMARCStatusError                = "error"

	DMARCSourceMonitored      = "monitored"
	DMARCSourceOrganizational = "organizational"

	DMARCErrorReasonTimeout = "timeout"
	DMARCErrorReasonLookup  = "dns_failure"

	DMARCInvalidReasonSyntax          = "syntax"
	DMARCInvalidReasonMalformed       = "malformed"
	DMARCInvalidReasonMissingP        = "missing_p"
	DMARCInvalidReasonBadPolicy       = "bad_policy"
	DMARCInvalidReasonBadPct          = "bad_pct"
	DMARCInvalidReasonBadAlignment    = "bad_alignment"
	DMARCInvalidReasonBadFailureOpt   = "bad_failure_opt"
	DMARCInvalidReasonBadReportFormat = "bad_report_format"
	DMARCInvalidReasonBadInterval     = "bad_interval"
	DMARCInvalidReasonDuplicateP      = "duplicate_p"
	DMARCInvalidReasonDuplicateTag    = "duplicate_tag"

	DMARCWarnPartialPct          = "partial_pct"
	DMARCWarnWeakSubdomainPolicy = "weak_subdomain_policy"
)

type DNSHealthDMARCParsed struct {
	P                  string   `json:"p"`
	PImplicit          bool     `json:"p_implicit,omitempty"`
	SP                 string   `json:"sp,omitempty"`
	SPDefault          bool     `json:"sp_default,omitempty"`
	NP                 string   `json:"np,omitempty"`
	NPDefault          bool     `json:"np_default,omitempty"`
	Pct                int      `json:"pct"`
	PctDefault         bool     `json:"pct_default,omitempty"`
	Rua                []string `json:"rua,omitempty"`
	Adkim              string   `json:"adkim"`
	AdkimDefault       bool     `json:"adkim_default,omitempty"`
	Aspf               string   `json:"aspf"`
	AspfDefault        bool     `json:"aspf_default,omitempty"`
	EffectiveP         string   `json:"effective_p,omitempty"`
	EffectiveFrom      string   `json:"effective_from,omitempty"`
	AppliesToSubdomain bool     `json:"applies_to_subdomain,omitempty"`
}

type DNSHealthDMARC struct {
	Status       string                `json:"status"`
	Reason       string                `json:"reason,omitempty"`
	LookupHost   string                `json:"lookup_host,omitempty"`
	LookupSource string                `json:"lookup_source,omitempty"`
	Record       string                `json:"record,omitempty"`
	Records      []string              `json:"records,omitempty"`
	RecordCount  int                   `json:"record_count,omitempty"`
	Parsed       *DNSHealthDMARCParsed `json:"parsed,omitempty"`
	Warnings     []string              `json:"warnings,omitempty"`
	LastGood     *DNSHealthDMARCSnap   `json:"last_good,omitempty"`
	LastGoodAt   *time.Time            `json:"last_good_at,omitempty"`
}

type DNSHealthDMARCSnap struct {
	Status       string                `json:"status"`
	Reason       string                `json:"reason,omitempty"`
	LookupHost   string                `json:"lookup_host,omitempty"`
	LookupSource string                `json:"lookup_source,omitempty"`
	Record       string                `json:"record,omitempty"`
	Records      []string              `json:"records,omitempty"`
	RecordCount  int                   `json:"record_count,omitempty"`
	Parsed       *DNSHealthDMARCParsed `json:"parsed,omitempty"`
	Warnings     []string              `json:"warnings,omitempty"`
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
	SPFPermReasonRedirectLoop   = "redirect_loop"
	SPFPermReasonIncludeNoSPF   = "include_no_spf"

	SPFWarnPlusAll         = "plus_all"
	SPFWarnQuestionAll     = "question_all"
	SPFWarnNoAll           = "no_all"
	SPFWarnRedirectIgnored = "redirect_ignored"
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
		SPFPermReasonTooManyMXNames, SPFPermReasonIncludeLoop, SPFPermReasonRedirectLoop, SPFPermReasonIncludeNoSPF:
		return true
	default:
		return false
	}
}

func spfWarningSafeForClient(w string) bool {
	switch w {
	case SPFWarnPlusAll, SPFWarnQuestionAll, SPFWarnNoAll, SPFWarnRedirectIgnored:
		return true
	default:
		return false
	}
}

func dmarcReasonSafeForClient(reason string) bool {
	switch reason {
	case DMARCErrorReasonTimeout, DMARCErrorReasonLookup,
		DMARCInvalidReasonSyntax, DMARCInvalidReasonMalformed, DMARCInvalidReasonMissingP,
		DMARCInvalidReasonBadPolicy, DMARCInvalidReasonBadPct, DMARCInvalidReasonBadAlignment,
		DMARCInvalidReasonBadFailureOpt, DMARCInvalidReasonBadReportFormat, DMARCInvalidReasonBadInterval,
		DMARCInvalidReasonDuplicateP, DMARCInvalidReasonDuplicateTag:
		return true
	default:
		return false
	}
}

func dmarcWarningSafeForClient(w string) bool {
	switch w {
	case DMARCWarnPartialPct, DMARCWarnWeakSubdomainPolicy:
		return true
	default:
		return false
	}
}

func dnsHealthDMARCClient(dmarc DNSHealthDMARC) DNSHealthDMARC {
	if dmarc.Status == "" && dmarc.Record == "" && dmarc.Reason == "" && dmarc.LookupHost == "" &&
		dmarc.LookupSource == "" && dmarc.RecordCount == 0 && dmarc.Parsed == nil && len(dmarc.Warnings) == 0 &&
		dmarc.LastGood == nil {
		return DNSHealthDMARC{Status: DMARCStatusUnchecked}
	}
	status := dmarc.Status
	if status == "" {
		status = DMARCStatusMissing
	}
	safe := DNSHealthDMARC{Status: status}
	if dmarcReasonSafeForClient(dmarc.Reason) {
		safe.Reason = dmarc.Reason
	}
	if dmarc.LookupHost != "" {
		safe.LookupHost = dmarc.LookupHost
	}
	if dmarc.LookupSource != "" {
		safe.LookupSource = dmarc.LookupSource
	}
	if dmarc.Record != "" {
		safe.Record = dmarc.Record
	}
	if len(dmarc.Records) > 0 {
		safe.Records = append([]string(nil), dmarc.Records...)
	}
	if dmarc.RecordCount > 0 {
		safe.RecordCount = dmarc.RecordCount
	}
	if dmarc.Parsed != nil {
		p := *dmarc.Parsed
		safe.Parsed = &p
	}
	for _, w := range dmarc.Warnings {
		if dmarcWarningSafeForClient(w) {
			safe.Warnings = append(safe.Warnings, w)
		}
	}
	if dmarc.LastGood != nil {
		g := *dmarc.LastGood
		safe.LastGood = &g
	}
	if dmarc.LastGoodAt != nil {
		t := *dmarc.LastGoodAt
		safe.LastGoodAt = &t
	}
	return safe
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
			MX:    dnsHealthMXClient(row.Checks.V.MX),
			SPF:   dnsHealthSPFClient(row.Checks.V.SPF),
			DMARC: dnsHealthDMARCClient(row.Checks.V.DMARC),
		},
	}
}

func mxIsSuccessful(mx DNSHealthMX) bool {
	return mx.Status != MXStatusError
}

func spfIsSuccessful(spf DNSHealthSPF) bool {
	return spf.Status != SPFStatusError
}

func dmarcIsSuccessful(dmarc DNSHealthDMARC) bool {
	return dmarc.Status != DMARCStatusError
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

func dmarcSnapFrom(dmarc DNSHealthDMARC) DNSHealthDMARCSnap {
	return DNSHealthDMARCSnap{
		Status:       dmarc.Status,
		Reason:       dmarc.Reason,
		LookupHost:   dmarc.LookupHost,
		LookupSource: dmarc.LookupSource,
		Record:       dmarc.Record,
		RecordCount:  dmarc.RecordCount,
		Parsed:       dmarc.Parsed,
		Warnings:     dmarc.Warnings,
	}
}

// MergeDNSHealthChecks carries last-good snapshots forward when a check fails.
func MergeDNSHealthChecks(prev DNSHealthChecks, prevCheckedAt time.Time, next DNSHealthChecks) DNSHealthChecks {
	next.MX = mergeMXLastGood(prev.MX, prevCheckedAt, next.MX)
	next.SPF = mergeSPFLastGood(prev.SPF, prevCheckedAt, next.SPF)
	next.DMARC = mergeDMARCLastGood(prev.DMARC, prevCheckedAt, next.DMARC)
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

func mergeDMARCLastGood(prev DNSHealthDMARC, prevCheckedAt time.Time, dmarc DNSHealthDMARC) DNSHealthDMARC {
	if dmarc.Status == DMARCStatusError {
		if dmarcIsSuccessful(prev) {
			snap := dmarcSnapFrom(prev)
			dmarc.LastGood = &snap
			t := prevCheckedAt
			dmarc.LastGoodAt = &t
		} else if prev.LastGood != nil {
			dmarc.LastGood = prev.LastGood
			dmarc.LastGoodAt = prev.LastGoodAt
		}
	}
	return dmarc
}
