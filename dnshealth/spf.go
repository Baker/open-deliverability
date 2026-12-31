package dnshealth

import (
	"context"
	"log/slog"
	"net"
	"strings"
	"unicode"

	"app/dnsbl"
	"app/models"
)

const (
	spfMaxDNSLookups    = 10
	spfMaxVoidLookups   = 2
	spfMaxIncludeDepth  = 32
	spfMaxMXHostLookups = 10
	spfVersionPrefix    = "v=spf1"
	spfMechanismAll     = "all"
	spfMechanismInclude = "include"
	spfMechanismA       = "a"
	spfMechanismMX      = "mx"
	spfMechanismPTR     = "ptr"
	spfMechanismIP4     = "ip4"
	spfMechanismIP6     = "ip6"
	spfMechanismExists  = "exists"
	spfModifierRedirect = "redirect"
	spfModifierExp      = "exp"
)

var (
	spfKnownMechanisms = map[string]struct{}{
		spfMechanismAll: {}, spfMechanismInclude: {}, spfMechanismA: {}, spfMechanismMX: {},
		spfMechanismPTR: {}, spfMechanismIP4: {}, spfMechanismIP6: {}, spfMechanismExists: {},
	}
	spfKnownModifiers = map[string]struct{}{
		spfModifierRedirect: {}, spfModifierExp: {},
	}
)

type spfEvalCtx struct {
	lookup      dnsbl.RecordLookup
	dnsLookups  int
	voidLookups int
	permError   string
	tempError   bool
}

func CheckSPF(ctx context.Context, lookup dnsbl.RecordLookup, domain string) models.DNSHealthSPF {
	domain = strings.TrimSuffix(strings.TrimSpace(domain), ".")
	txt := lookup.LookupTXT(ctx, domain)
	if txt.Outcome == dnsbl.OutcomeTimeout || txt.Outcome == dnsbl.OutcomeError {
		logSPFLookupFailure(ctx, domain, txt)
		return models.DNSHealthSPF{Status: models.SPFStatusError}
	}
	if txt.Outcome == dnsbl.OutcomeNXDomain || txt.Outcome == dnsbl.OutcomeNoData {
		return models.DNSHealthSPF{Status: models.SPFStatusNone}
	}

	records := spfRecordsFromTXT(txt.Records)
	if len(records) == 0 {
		return models.DNSHealthSPF{Status: models.SPFStatusNone}
	}
	if len(records) > 1 {
		return models.DNSHealthSPF{
			Status: models.SPFStatusPermError,
			Reason: models.SPFPermReasonMultiple,
			Record: records[0],
		}
	}

	record := records[0]
	terms, errReason := parseSPFTerms(record)
	if errReason != "" {
		return models.DNSHealthSPF{
			Status: models.SPFStatusPermError,
			Reason: errReason,
			Record: record,
		}
	}

	warnings := spfWarnings(terms)
	eval := &spfEvalCtx{lookup: lookup}
	root := eval.buildChain(ctx, domain, record, terms, map[string]bool{strings.ToLower(domain): true}, 0)

	if eval.tempError {
		logSPFLookupFailure(ctx, domain, txt)
		return models.DNSHealthSPF{
			Status:      models.SPFStatusError,
			Record:      record,
			Chain:       root,
			LookupCount: eval.dnsLookups,
			VoidCount:   eval.voidLookups,
			Warnings:    warnings,
		}
	}
	if eval.permError != "" {
		return models.DNSHealthSPF{
			Status:      models.SPFStatusPermError,
			Reason:      eval.permError,
			Record:      record,
			Chain:       root,
			LookupCount: eval.dnsLookups,
			VoidCount:   eval.voidLookups,
			Warnings:    warnings,
		}
	}

	return models.DNSHealthSPF{
		Status:      models.SPFStatusOK,
		Record:      record,
		Chain:       root,
		LookupCount: eval.dnsLookups,
		VoidCount:   eval.voidLookups,
		Warnings:    warnings,
	}
}

func logSPFLookupFailure(ctx context.Context, domain string, answer dnsbl.TXTAnswer) {
	slog.InfoContext(ctx, "SPF DNS health check failed.", "domain", domain, "outcome", answer.Outcome, "reason", answer.ErrReason)
}

func spfRecordsFromTXT(txts []string) []string {
	var out []string
	for _, chunk := range txts {
		s := strings.TrimSpace(chunk)
		if len(s) >= len(spfVersionPrefix) && strings.EqualFold(s[:len(spfVersionPrefix)], spfVersionPrefix) {
			out = append(out, s)
		}
	}
	return out
}

func containsString(xs []string, v string) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

type spfTerm struct {
	raw       string
	qualifier string
	mech      string
	modifier  string
	value     string
}

func parseSPFTerms(record string) ([]spfTerm, string) {
	parts := strings.Fields(record)
	if len(parts) == 0 || !strings.EqualFold(parts[0], spfVersionPrefix) {
		return nil, models.SPFPermReasonSyntax
	}
	var terms []spfTerm
	var redirectCount, expCount int
	for _, part := range parts[1:] {
		t, reason := parseSPFPart(part)
		if reason != "" {
			return nil, reason
		}
		if t.modifier != "" {
			switch t.modifier {
			case spfModifierRedirect:
				redirectCount++
				if redirectCount > 1 {
					return nil, models.SPFPermReasonSyntax
				}
			case spfModifierExp:
				expCount++
				if expCount > 1 {
					return nil, models.SPFPermReasonSyntax
				}
			}
		}
		terms = append(terms, t)
	}
	return terms, ""
}

func parseSPFPart(part string) (spfTerm, string) {
	t := spfTerm{raw: part}
	if idx := strings.Index(part, "="); idx >= 0 {
		name := strings.ToLower(part[:idx])
		if _, ok := spfKnownModifiers[name]; !ok {
			return t, models.SPFPermReasonSyntax
		}
		t.modifier = name
		t.value = part[idx+1:]
		if t.value == "" || !validSPFDomainSpec(t.value) {
			return t, models.SPFPermReasonSyntax
		}
		return t, ""
	}

	qual := "+"
	body := part
	if len(body) > 0 && strings.ContainsRune("+-~?", rune(body[0])) {
		qual = body[:1]
		body = body[1:]
	}
	if body == "" {
		return t, models.SPFPermReasonSyntax
	}

	var mech, val string
	if colon := strings.Index(body, ":"); colon >= 0 {
		mech = strings.ToLower(body[:colon])
		val = body[colon+1:]
	} else if slash := strings.Index(body, "/"); slash >= 0 {
		mech = strings.ToLower(body[:slash])
		val = body[slash:]
	} else {
		mech = strings.ToLower(body)
	}

	if _, ok := spfKnownMechanisms[mech]; !ok {
		return t, models.SPFPermReasonSyntax
	}
	t.qualifier = qual
	t.mech = mech
	t.value = val

	switch mech {
	case spfMechanismIP4, spfMechanismIP6:
		if val != "" && !validIPCIDR(mech, val) {
			return t, models.SPFPermReasonSyntax
		}
	case spfMechanismInclude, spfMechanismExists:
		if val == "" || !validSPFDomainSpec(val) {
			return t, models.SPFPermReasonSyntax
		}
	case spfMechanismA, spfMechanismMX, spfMechanismPTR:
		if val != "" && !validSPFAMechValue(val) {
			return t, models.SPFPermReasonSyntax
		}
	case spfMechanismAll:
		if val != "" {
			return t, models.SPFPermReasonSyntax
		}
	}
	return t, ""
}

func validIPCIDR(mech, val string) bool {
	if strings.Contains(val, ":") && mech == spfMechanismIP4 {
		return false
	}
	host, _, err := net.ParseCIDR(val)
	if err != nil {
		ip := net.ParseIP(val)
		return ip != nil
	}
	return host != nil
}

func validSPFAMechValue(val string) bool {
	if val == "" {
		return false
	}
	domain, cidr, ok := strings.Cut(val, "/")
	if !ok {
		return validSPFDomainSpec(domain)
	}
	if !validSPFDomainSpec(domain) {
		return false
	}
	_, _, err := net.ParseCIDR("0.0.0.0" + cidr)
	if err != nil {
		_, _, err = net.ParseCIDR("::" + cidr)
	}
	return err == nil
}

func validSPFDomainSpec(spec string) bool {
	if spec == "" || len(spec) > 253 {
		return false
	}
	if strings.Contains(spec, "%") {
		// Macro-heavy specs are allowed but must not be empty labels.
		spec = strings.ReplaceAll(spec, "%{", "x")
		spec = strings.ReplaceAll(spec, "%", "x")
	}
	labels := strings.Split(strings.TrimSuffix(spec, "."), ".")
	for _, label := range labels {
		if label == "" || len(label) > 63 {
			return false
		}
		for _, r := range label {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' {
				return false
			}
		}
	}
	return true
}

func spfWarnings(terms []spfTerm) []string {
	var warnings []string
	hasAll := false
	hasRedirect := false
	for _, t := range terms {
		if t.modifier == spfModifierRedirect {
			hasRedirect = true
		}
		if t.mech == spfMechanismAll {
			hasAll = true
			switch t.qualifier {
			case "+":
				warnings = append(warnings, models.SPFWarnPlusAll)
			case "?":
				warnings = append(warnings, models.SPFWarnQuestionAll)
			}
		}
	}
	if !hasAll && !hasRedirect {
		warnings = append(warnings, models.SPFWarnNoAll)
	}
	return warnings
}

func (e *spfEvalCtx) noteLookup(void bool) {
	e.dnsLookups++
	if void {
		e.voidLookups++
	}
	if e.permError == "" && e.dnsLookups > spfMaxDNSLookups {
		e.permError = models.SPFPermReasonTooManyLookups
	}
	if e.permError == "" && e.voidLookups > spfMaxVoidLookups {
		e.permError = models.SPFPermReasonTooManyVoid
	}
}

func (e *spfEvalCtx) buildChain(ctx context.Context, domain, record string, terms []spfTerm, seen map[string]bool, depth int) *models.DNSHealthSPFNode {
	node := &models.DNSHealthSPFNode{
		Domain: domain,
		Record: record,
	}
	if depth >= spfMaxIncludeDepth {
		node.Error = models.SPFPermReasonSyntax
		if e.permError == "" {
			e.permError = models.SPFPermReasonSyntax
		}
		return node
	}

	redirected := false
	for _, t := range terms {
		if e.permError != "" || e.tempError {
			break
		}
		before := e.dnsLookups
		switch {
		case t.modifier == spfModifierRedirect:
			childDomain := strings.TrimSuffix(t.value, ".")
			child := e.expandInclude(ctx, childDomain, seen, depth+1)
			if child != nil {
				node.Children = append(node.Children, *child)
			}
			redirected = true
		case t.mech == spfMechanismInclude:
			childDomain := strings.TrimSuffix(t.value, ".")
			child := e.expandInclude(ctx, childDomain, seen, depth+1)
			if child != nil {
				node.Children = append(node.Children, *child)
			}
		case t.mech == spfMechanismA:
			target := domain
			if t.value != "" {
				d, _, _ := strings.Cut(t.value, "/")
				target = strings.TrimSuffix(d, ".")
			}
			e.countA(ctx, target)
		case t.mech == spfMechanismMX:
			target := domain
			if t.value != "" {
				d, _, _ := strings.Cut(t.value, "/")
				target = strings.TrimSuffix(d, ".")
			}
			e.countMX(ctx, target)
		case t.mech == spfMechanismPTR:
			e.countPTR()
		case t.mech == spfMechanismExists:
			target := strings.TrimSuffix(t.value, ".")
			e.countExistsTXT(ctx, target)
		}
		node.LookupContribution += e.dnsLookups - before
		if redirected {
			break
		}
	}
	return node
}

func (e *spfEvalCtx) expandInclude(ctx context.Context, domain string, seen map[string]bool, depth int) *models.DNSHealthSPFNode {
	key := strings.ToLower(domain)
	if seen[key] {
		node := &models.DNSHealthSPFNode{Domain: domain, Error: models.SPFPermReasonSyntax}
		if e.permError == "" {
			e.permError = models.SPFPermReasonSyntax
		}
		return node
	}
	seen[key] = true
	defer delete(seen, key)

	e.noteLookup(false)
	txt := e.lookup.LookupTXT(ctx, domain)
	if txt.Outcome == dnsbl.OutcomeTimeout || txt.Outcome == dnsbl.OutcomeError {
		e.tempError = true
		return &models.DNSHealthSPFNode{Domain: domain, LookupContribution: 1}
	}
	if txt.Outcome == dnsbl.OutcomeNXDomain || txt.Outcome == dnsbl.OutcomeNoData {
		e.voidLookups++
		if e.permError == "" && e.voidLookups > spfMaxVoidLookups {
			e.permError = models.SPFPermReasonTooManyVoid
		}
		return &models.DNSHealthSPFNode{Domain: domain, LookupContribution: 1}
	}

	records := spfRecordsFromTXT(txt.Records)
	if len(records) != 1 {
		node := &models.DNSHealthSPFNode{
			Domain:             domain,
			Error:              models.SPFPermReasonSyntax,
			LookupContribution: 1,
		}
		if e.permError == "" {
			e.permError = models.SPFPermReasonSyntax
		}
		return node
	}
	childRecord := records[0]
	terms, reason := parseSPFTerms(childRecord)
	if reason != "" {
		return &models.DNSHealthSPFNode{Domain: domain, Record: childRecord, Error: reason, LookupContribution: 1}
	}
	child := e.buildChain(ctx, domain, childRecord, terms, seen, depth)
	child.LookupContribution += 1
	return child
}

func (e *spfEvalCtx) countExistsTXT(ctx context.Context, domain string) {
	e.noteLookup(false)
	txt := e.lookup.LookupTXT(ctx, domain)
	if txt.Outcome == dnsbl.OutcomeTimeout || txt.Outcome == dnsbl.OutcomeError {
		e.tempError = true
		return
	}
	if txt.Outcome == dnsbl.OutcomeNXDomain || txt.Outcome == dnsbl.OutcomeNoData {
		e.voidLookups++
		if e.permError == "" && e.voidLookups > spfMaxVoidLookups {
			e.permError = models.SPFPermReasonTooManyVoid
		}
	}
}

func (e *spfEvalCtx) countPTR() {
	e.noteLookup(false)
}

func (e *spfEvalCtx) countA(ctx context.Context, domain string) {
	e.noteLookup(false)
	a := e.lookup.LookupA(ctx, domain)
	if a.Outcome == dnsbl.OutcomeTimeout || a.Outcome == dnsbl.OutcomeError {
		e.tempError = true
		return
	}
	if a.Outcome == dnsbl.OutcomeNXDomain || a.Outcome == dnsbl.OutcomeNoData {
		e.voidLookups++
		if e.permError == "" && e.voidLookups > spfMaxVoidLookups {
			e.permError = models.SPFPermReasonTooManyVoid
		}
	}
}

func (e *spfEvalCtx) countMX(ctx context.Context, domain string) {
	e.noteLookup(false)
	mx := e.lookup.LookupMX(ctx, domain)
	if mx.Outcome == dnsbl.OutcomeTimeout || mx.Outcome == dnsbl.OutcomeError {
		e.tempError = true
		return
	}
	if mx.Outcome == dnsbl.OutcomeNXDomain || mx.Outcome == dnsbl.OutcomeNoData {
		e.voidLookups++
		if e.permError == "" && e.voidLookups > spfMaxVoidLookups {
			e.permError = models.SPFPermReasonTooManyVoid
		}
		return
	}
	hosts := 0
	for _, r := range mx.Records {
		if isNullMXHostSPF(r.Host) {
			continue
		}
		hosts++
		if hosts > spfMaxMXHostLookups {
			if e.permError == "" {
				e.permError = models.SPFPermReasonSyntax
			}
			return
		}
		host := strings.TrimSuffix(strings.TrimSpace(r.Host), ".")
		e.countA(ctx, host)
	}
}

func isNullMXHostSPF(host string) bool {
	host = strings.TrimSuffix(strings.TrimSpace(host), ".")
	return host == "" || host == "."
}
