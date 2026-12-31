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
	failDomain  string
	failOutcome dnsbl.Outcome
	failReason  string
}

func CheckSPF(ctx context.Context, lookup dnsbl.RecordLookup, domain string) models.DNSHealthSPF {
	domain = strings.TrimSuffix(strings.TrimSpace(domain), ".")
	txt := lookup.LookupTXT(ctx, domain)
	if txt.Outcome == dnsbl.OutcomeTimeout || txt.Outcome == dnsbl.OutcomeError {
		logSPFLookupFailure(ctx, domain, txt.Outcome, txt.ErrReason)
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
			Status:  models.SPFStatusPermError,
			Reason:  models.SPFPermReasonMultiple,
			Record:  records[0],
			Records: append([]string(nil), records...),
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

	eval := &spfEvalCtx{lookup: lookup}
	root := eval.buildChain(ctx, domain, record, terms, map[string]bool{strings.ToLower(domain): true}, 0)

	warnings := effectiveSPFWarnings(eval, ctx, domain, record, terms, root)

	if eval.tempError {
		logSPFLookupFailure(ctx, eval.failDomain, eval.failOutcome, eval.failReason)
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

func logSPFLookupFailure(ctx context.Context, domain string, outcome dnsbl.Outcome, reason string) {
	slog.InfoContext(ctx, "SPF DNS health check failed.", "domain", domain, "outcome", outcome, "reason", reason)
}

func (e *spfEvalCtx) markLookupFailure(domain string, outcome dnsbl.Outcome, reason string) {
	e.tempError = true
	e.failDomain = domain
	e.failOutcome = outcome
	e.failReason = reason
}

func spfRecordsFromTXT(txts []string) []string {
	var out []string
	for _, chunk := range txts {
		if isSPFTXTRecord(chunk) {
			out = append(out, strings.TrimSpace(chunk))
		}
	}
	return out
}

func isSPFTXTRecord(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < len(spfVersionPrefix) {
		return false
	}
	if !strings.EqualFold(s[:len(spfVersionPrefix)], spfVersionPrefix) {
		return false
	}
	rest := s[len(spfVersionPrefix):]
	return rest == "" || rest[0] == ' '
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

func spfDomainSpecHasMacro(spec string) bool {
	return strings.Contains(spec, "%{")
}

func validSPFDomainSpec(spec string) bool {
	if spec == "" || len(spec) > 253 {
		return false
	}
	if spfDomainSpecHasMacro(spec) {
		return validSPFMacroDomainSpec(spec)
	}
	labels := strings.Split(strings.TrimSuffix(spec, "."), ".")
	for _, label := range labels {
		if !validSPFPlainLabel(label) {
			return false
		}
	}
	return true
}

func validSPFPlainLabel(label string) bool {
	if label == "" || len(label) > 63 {
		return false
	}
	for _, r := range label {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

func validSPFMacroDomainSpec(spec string) bool {
	labels := strings.Split(strings.TrimSuffix(spec, "."), ".")
	for _, label := range labels {
		if !validSPFMacroLabel(label) {
			return false
		}
	}
	return true
}

func validSPFMacroLabel(label string) bool {
	if label == "" || len(label) > 63 {
		return false
	}
	i := 0
	for i < len(label) {
		if strings.HasPrefix(label[i:], "%{") {
			end := strings.Index(label[i:], "}")
			if end < 0 {
				return false
			}
			macro := label[i : i+end+1]
			if !validSPFMacroDelimiter(macro) {
				return false
			}
			i += end + 1
			continue
		}
		r := rune(label[i])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' {
			return false
		}
		i++
	}
	return true
}

func validSPFMacroDelimiter(m string) bool {
	if len(m) < 4 || !strings.HasPrefix(m, "%{") || !strings.HasSuffix(m, "}") {
		return false
	}
	inner := m[2 : len(m)-1]
	if inner == "" || len(inner) > 40 {
		return false
	}
	for _, r := range inner {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func termsHaveAll(terms []spfTerm) bool {
	for _, t := range terms {
		if t.mech == spfMechanismAll {
			return true
		}
	}
	return false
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
	if hasAll && hasRedirect {
		warnings = append(warnings, models.SPFWarnRedirectIgnored)
	}
	return warnings
}

func spfChainChild(chain *models.DNSHealthSPFNode, domain string) *models.DNSHealthSPFNode {
	if chain == nil {
		return nil
	}
	want := strings.ToLower(strings.TrimSuffix(domain, "."))
	for i := range chain.Children {
		child := &chain.Children[i]
		got := strings.ToLower(strings.TrimSuffix(child.Domain, "."))
		if got == want {
			return child
		}
	}
	return nil
}

func spfRedirectKey(domain string) string {
	return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain), "."))
}

func (eval *spfEvalCtx) markRedirectLoop() {
	if eval.permError == "" {
		eval.permError = models.SPFPermReasonRedirectLoop
	}
}

func (eval *spfEvalCtx) redirectWalkLimitReached(visited map[string]bool) bool {
	if len(visited) >= spfMaxDNSLookups || eval.dnsLookups >= spfMaxDNSLookups {
		if eval.permError == "" {
			eval.permError = models.SPFPermReasonTooManyLookups
		}
		return true
	}
	return false
}

func (eval *spfEvalCtx) resolveRedirectWarningTerms(ctx context.Context, target string, chain *models.DNSHealthSPFNode, visited map[string]bool) ([]spfTerm, bool) {
	if eval.redirectWalkLimitReached(visited) {
		return nil, false
	}
	target = strings.TrimSuffix(target, ".")
	key := spfRedirectKey(target)
	if visited[key] {
		eval.markRedirectLoop()
		return nil, false
	}
	visited[key] = true
	defer delete(visited, key)

	var record string
	var childChain *models.DNSHealthSPFNode
	if child := spfChainChild(chain, target); child != nil && child.Record != "" {
		record = child.Record
		childChain = child
	} else {
		eval.noteLookup()
		if eval.redirectWalkLimitReached(visited) {
			return nil, false
		}
		txt := eval.lookup.LookupTXT(ctx, target)
		if txt.Outcome == dnsbl.OutcomeTimeout || txt.Outcome == dnsbl.OutcomeError {
			return nil, false
		}
		records := spfRecordsFromTXT(txt.Records)
		if len(records) != 1 {
			return nil, false
		}
		record = records[0]
	}
	terms, reason := parseSPFTerms(record)
	if reason != "" {
		return nil, false
	}
	return eval.followRedirectWarningTerms(ctx, terms, childChain, visited)
}

func (eval *spfEvalCtx) followRedirectWarningTerms(ctx context.Context, terms []spfTerm, chain *models.DNSHealthSPFNode, visited map[string]bool) ([]spfTerm, bool) {
	if termsHaveAll(terms) {
		return terms, true
	}
	for _, t := range terms {
		if t.modifier == spfModifierRedirect && !spfDomainSpecHasMacro(t.value) {
			return eval.resolveRedirectWarningTerms(ctx, t.value, chain, visited)
		}
	}
	return terms, true
}

func effectiveSPFWarnings(eval *spfEvalCtx, ctx context.Context, domain, record string, terms []spfTerm, chain *models.DNSHealthSPFNode) []string {
	visited := map[string]bool{spfRedirectKey(domain): true}
	if termsHaveAll(terms) {
		return spfWarnings(terms)
	}
	for _, t := range terms {
		if t.modifier != spfModifierRedirect || spfDomainSpecHasMacro(t.value) {
			continue
		}
		if final, ok := eval.resolveRedirectWarningTerms(ctx, t.value, chain, visited); ok {
			return spfWarnings(final)
		}
		break
	}
	return spfWarnings(terms)
}

func (e *spfEvalCtx) noteLookup() {
	e.dnsLookups++
	if e.permError == "" && e.dnsLookups > spfMaxDNSLookups {
		e.permError = models.SPFPermReasonTooManyLookups
	}
	e.checkVoidLimit()
}

func (e *spfEvalCtx) noteVoid() {
	e.voidLookups++
	e.checkVoidLimit()
}

func (e *spfEvalCtx) checkVoidLimit() {
	if e.permError == "" && e.voidLookups > spfMaxVoidLookups {
		e.permError = models.SPFPermReasonTooManyVoid
	}
}

func (e *spfEvalCtx) stampIncludeHop(parent, child *models.DNSHealthSPFNode, before int) {
	parent.LookupContribution++
	parent.CumulativeLookups = before + 1
	if parent.CumulativeLookups > spfMaxDNSLookups {
		parent.ExceedsLookupLimit = true
	}
	if child != nil {
		atInclude := before + 1
		if child.CumulativeLookups < atInclude {
			child.CumulativeLookups = atInclude
		}
		if child.CumulativeLookups > spfMaxDNSLookups {
			child.ExceedsLookupLimit = true
		}
	}
}

func (e *spfEvalCtx) stampTerm(node *models.DNSHealthSPFNode, before, added int) {
	if added <= 0 {
		return
	}
	node.LookupContribution += added
	if e.dnsLookups > node.CumulativeLookups {
		node.CumulativeLookups = e.dnsLookups
	}
	if node.CumulativeLookups > spfMaxDNSLookups {
		node.ExceedsLookupLimit = true
	}
}

func (e *spfEvalCtx) clearLookupHop(node *models.DNSHealthSPFNode) {
	node.LookupContribution = 0
	node.CumulativeLookups = 0
	node.ExceedsLookupLimit = false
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

	hasAll := termsHaveAll(terms)
	redirected := false
	for _, t := range terms {
		if e.permError != "" || e.tempError {
			break
		}
		before := e.dnsLookups
		switch {
		case t.modifier == spfModifierRedirect:
			if hasAll {
				continue
			}
			if spfDomainSpecHasMacro(t.value) {
				node.Children = append(node.Children, models.DNSHealthSPFNode{
					Domain:           t.value,
					Term:             t.raw,
					MacroUnevaluated: true,
				})
				continue
			}
			childDomain := strings.TrimSuffix(t.value, ".")
			child := e.expandInclude(ctx, childDomain, domain, seen, depth+1, spfModifierRedirect)
			if child != nil {
				e.stampIncludeHop(node, child, before)
				if child.Error != "" {
					e.clearLookupHop(child)
				}
				node.Children = append(node.Children, *child)
			}
			redirected = true
		case t.mech == spfMechanismInclude:
			if spfDomainSpecHasMacro(t.value) {
				node.Children = append(node.Children, models.DNSHealthSPFNode{
					Domain:           t.value,
					Term:             t.raw,
					IncludedFrom:     domain,
					MacroUnevaluated: true,
				})
				continue
			}
			childDomain := strings.TrimSuffix(t.value, ".")
			child := e.expandInclude(ctx, childDomain, domain, seen, depth+1, spfMechanismInclude)
			if child != nil {
				e.stampIncludeHop(node, child, before)
				if child.Error != "" {
					e.clearLookupHop(child)
				}
				node.Children = append(node.Children, *child)
			}
		case t.mech == spfMechanismA:
			if t.value != "" && spfDomainSpecHasMacro(strings.SplitN(t.value, "/", 2)[0]) {
				node.Children = append(node.Children, models.DNSHealthSPFNode{
					Domain:           t.value,
					Term:             t.raw,
					MacroUnevaluated: true,
				})
				continue
			}
			target := domain
			if t.value != "" {
				d, _, _ := strings.Cut(t.value, "/")
				target = strings.TrimSuffix(d, ".")
			}
			if void := e.countA(ctx, target); void {
				node.Children = append(node.Children, models.DNSHealthSPFNode{
					Domain: target,
					Term:   t.raw,
					Void:   true,
				})
			}
			e.stampTerm(node, before, e.dnsLookups-before)
		case t.mech == spfMechanismMX:
			if t.value != "" && spfDomainSpecHasMacro(strings.SplitN(t.value, "/", 2)[0]) {
				node.Children = append(node.Children, models.DNSHealthSPFNode{
					Domain:           t.value,
					Term:             t.raw,
					MacroUnevaluated: true,
				})
				continue
			}
			target := domain
			if t.value != "" {
				d, _, _ := strings.Cut(t.value, "/")
				target = strings.TrimSuffix(d, ".")
			}
			e.countMX(ctx, target)
			e.stampTerm(node, before, e.dnsLookups-before)
		case t.mech == spfMechanismPTR:
			e.countPTR()
			e.stampTerm(node, before, e.dnsLookups-before)
		case t.mech == spfMechanismExists:
			if spfDomainSpecHasMacro(t.value) {
				node.Children = append(node.Children, models.DNSHealthSPFNode{
					Domain:           t.value,
					Term:             t.raw,
					MacroUnevaluated: true,
				})
				continue
			}
			target := strings.TrimSuffix(t.value, ".")
			if void := e.countExistsTXT(ctx, target); void {
				node.Children = append(node.Children, models.DNSHealthSPFNode{
					Domain: target,
					Term:   t.raw,
					Void:   true,
				})
			}
			e.stampTerm(node, before, e.dnsLookups-before)
		}
		if redirected {
			break
		}
	}
	return node
}

func (e *spfEvalCtx) expandInclude(ctx context.Context, domain, parentDomain string, seen map[string]bool, depth int, hop string) *models.DNSHealthSPFNode {
	key := strings.ToLower(domain)
	if seen[key] {
		loopErr := models.SPFPermReasonIncludeLoop
		if hop == spfModifierRedirect {
			loopErr = models.SPFPermReasonRedirectLoop
		}
		node := &models.DNSHealthSPFNode{
			Domain:       domain,
			IncludedFrom: parentDomain,
			Error:        loopErr,
		}
		if e.permError == "" {
			e.permError = loopErr
		}
		return node
	}
	seen[key] = true
	defer delete(seen, key)

	e.noteLookup()
	txt := e.lookup.LookupTXT(ctx, domain)
	if txt.Outcome == dnsbl.OutcomeTimeout || txt.Outcome == dnsbl.OutcomeError {
		e.markLookupFailure(domain, txt.Outcome, txt.ErrReason)
		return &models.DNSHealthSPFNode{Domain: domain, IncludedFrom: parentDomain}
	}

	records := spfRecordsFromTXT(txt.Records)
	if len(records) == 0 {
		node := &models.DNSHealthSPFNode{
			Domain:       domain,
			IncludedFrom: parentDomain,
			Error:        models.SPFPermReasonIncludeNoSPF,
		}
		if e.permError == "" {
			e.permError = models.SPFPermReasonIncludeNoSPF
		}
		return node
	}
	if len(records) > 1 {
		node := &models.DNSHealthSPFNode{
			Domain:       domain,
			IncludedFrom: parentDomain,
			Error:        models.SPFPermReasonMultiple,
		}
		if e.permError == "" {
			e.permError = models.SPFPermReasonMultiple
		}
		return node
	}

	childRecord := records[0]
	terms, reason := parseSPFTerms(childRecord)
	if reason != "" {
		node := &models.DNSHealthSPFNode{
			Domain:       domain,
			Record:       childRecord,
			IncludedFrom: parentDomain,
			Error:        reason,
		}
		if e.permError == "" {
			e.permError = reason
		}
		return node
	}
	return e.buildChain(ctx, domain, childRecord, terms, seen, depth)
}

func (e *spfEvalCtx) countExistsTXT(ctx context.Context, domain string) bool {
	e.noteLookup()
	txt := e.lookup.LookupTXT(ctx, domain)
	if txt.Outcome == dnsbl.OutcomeTimeout || txt.Outcome == dnsbl.OutcomeError {
		e.markLookupFailure(domain, txt.Outcome, txt.ErrReason)
		return false
	}
	if txt.Outcome == dnsbl.OutcomeNXDomain || txt.Outcome == dnsbl.OutcomeNoData {
		e.noteVoid()
		return true
	}
	return false
}

func (e *spfEvalCtx) countPTR() {
	e.noteLookup()
}

func (e *spfEvalCtx) countA(ctx context.Context, domain string) bool {
	e.noteLookup()
	a := e.lookup.LookupA(ctx, domain)
	if a.Outcome == dnsbl.OutcomeTimeout || a.Outcome == dnsbl.OutcomeError {
		e.markLookupFailure(domain, a.Outcome, a.ErrReason)
		return false
	}
	aaaa := e.lookup.LookupAAAA(ctx, domain)
	if aaaa.Outcome == dnsbl.OutcomeTimeout || aaaa.Outcome == dnsbl.OutcomeError {
		e.markLookupFailure(domain, aaaa.Outcome, aaaa.ErrReason)
		return false
	}
	aEmpty := a.Outcome == dnsbl.OutcomeNXDomain || a.Outcome == dnsbl.OutcomeNoData
	aaaaEmpty := aaaa.Outcome == dnsbl.OutcomeNXDomain || aaaa.Outcome == dnsbl.OutcomeNoData
	if aEmpty && aaaaEmpty {
		e.noteVoid()
		return true
	}
	return false
}

func (e *spfEvalCtx) countMX(ctx context.Context, domain string) {
	e.noteLookup()
	mx := e.lookup.LookupMX(ctx, domain)
	if mx.Outcome == dnsbl.OutcomeTimeout || mx.Outcome == dnsbl.OutcomeError {
		e.markLookupFailure(domain, mx.Outcome, mx.ErrReason)
		return
	}
	if mx.Outcome == dnsbl.OutcomeNXDomain || mx.Outcome == dnsbl.OutcomeNoData {
		e.noteVoid()
		return
	}
	hosts := 0
	var hostnames []string
	for _, r := range mx.Records {
		if isNullMXHostSPF(r.Host) {
			continue
		}
		hosts++
		hostnames = append(hostnames, strings.TrimSuffix(strings.TrimSpace(r.Host), "."))
	}
	if hosts > spfMaxMXHostLookups {
		if e.permError == "" {
			e.permError = models.SPFPermReasonTooManyMXNames
		}
		return
	}
	for _, host := range hostnames {
		e.checkMXHostVoid(ctx, host)
	}
}

func (e *spfEvalCtx) checkMXHostVoid(ctx context.Context, host string) {
	a := e.lookup.LookupA(ctx, host)
	if a.Outcome == dnsbl.OutcomeTimeout || a.Outcome == dnsbl.OutcomeError {
		e.markLookupFailure(host, a.Outcome, a.ErrReason)
		return
	}
	aaaa := e.lookup.LookupAAAA(ctx, host)
	if aaaa.Outcome == dnsbl.OutcomeTimeout || aaaa.Outcome == dnsbl.OutcomeError {
		e.markLookupFailure(host, aaaa.Outcome, aaaa.ErrReason)
		return
	}
	aEmpty := a.Outcome == dnsbl.OutcomeNXDomain || a.Outcome == dnsbl.OutcomeNoData
	aaaaEmpty := aaaa.Outcome == dnsbl.OutcomeNXDomain || aaaa.Outcome == dnsbl.OutcomeNoData
	if aEmpty && aaaaEmpty {
		e.noteVoid()
	}
}

func isNullMXHostSPF(host string) bool {
	host = strings.TrimSuffix(strings.TrimSpace(host), ".")
	return host == "" || host == "."
}
