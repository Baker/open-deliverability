package catalog

import "strings"

const (
	rfc5782IPv4Test     = "127.0.0.2"
	rfc5782IPv4Negative = "127.0.0.1"
	// RFC 5782 section 5 IPv6 test entries (IPv4-mapped).
	rfc5782IPv6Test      = "::ffff:7f00:2"
	rfc5782IPv6Negative  = "::ffff:7f00:1"
	rfc5782TestDomain    = "TEST"
	rfc5782InvalidDomain = "INVALID"
)

// DefaultTestTarget is the operator-documented probe target for zone health checks.
func DefaultTestTarget(zone, kind string) string {
	zone = strings.Trim(strings.ToLower(strings.TrimSpace(zone)), ".")
	switch kind {
	case "ipv4":
		return rfc5782IPv4Test
	case "ipv6":
		if target, ok := ipv6TestTargets[zone]; ok {
			return target
		}
		return rfc5782IPv6Test
	case "domain":
		if target, ok := domainTestTargets[zone]; ok {
			return target
		}
		return rfc5782TestDomain
	default:
		return ""
	}
}

// NegativeTestTarget is the RFC 5782 “must not be listed” probe for wildcard detection.
func NegativeTestTarget(zone, kind string) string {
	zone = strings.Trim(strings.ToLower(strings.TrimSpace(zone)), ".")
	switch kind {
	case "ipv4":
		return rfc5782IPv4Negative
	case "ipv6":
		if target, ok := ipv6NegativeTestTargets[zone]; ok {
			return target
		}
		return rfc5782IPv6Negative
	case "domain":
		if target, ok := domainNegativeTestTargets[zone]; ok {
			return target
		}
		return rfc5782InvalidDomain
	default:
		return ""
	}
}

// ipv6TestTargets use RFC 5782 mapped IPv6 entries verified on MultiRBL for each zone.
var ipv6TestTargets = map[string]string{
	// https://multirbl.valli.org/detail/zen.spamhaus.org.html
	"zen.spamhaus.org": rfc5782IPv6Test,
	// https://multirbl.valli.org/detail/dnsbl.dronebl.org.html
	"dnsbl.dronebl.org": rfc5782IPv6Test,
	// https://multirbl.valli.org/detail/dnsbl.spfbl.net.html
	"dnsbl.spfbl.net": rfc5782IPv6Test,
	// https://multirbl.valli.org/detail/all.s5h.net.html
	"all.s5h.net": rfc5782IPv6Test,
}

var ipv6NegativeTestTargets = map[string]string{
	"zen.spamhaus.org":  rfc5782IPv6Negative,
	"dnsbl.dronebl.org": rfc5782IPv6Negative,
	"dnsbl.spfbl.net":   rfc5782IPv6Negative,
	"all.s5h.net":       rfc5782IPv6Negative,
}

// domainTestTargets are documented probe hostnames only.
var domainTestTargets = map[string]string{
	// https://www.spamhaus.org/faqs/domain-blocklist/ (Testing the DBL)
	"dbl.spamhaus.org": "dbltest.com",
	// https://www.surbl.org/faqs (What testpoints are in the SURBL data?)
	"multi.surbl.org": "test.surbl.org",
	// https://www.uribl.com/about.shtml (Testing)
	"multi.uribl.com": "test.uribl.com",
}

var domainNegativeTestTargets = map[string]string{
	// https://multirbl.valli.org/detail/dnsbl.spfbl.net.html
	"dnsbl.spfbl.net": "invalid",
}

// KeyRequired reports whether a list needs a private query zone before lookups work.
func KeyRequired(zone string) bool {
	zone = strings.Trim(strings.ToLower(strings.TrimSpace(zone)), ".")
	for _, suffix := range keyRequiredSuffixes {
		if strings.HasSuffix(zone, suffix) {
			return true
		}
	}
	return false
}

var keyRequiredSuffixes = []string{
	".abusix.zone",
	"invaluement.com",
	"spamrats.com",
}
