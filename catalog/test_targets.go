package catalog

import "strings"

// RFC 5782 section 5 requires domain-name DNSxLs to list the reserved name TEST.
const rfc5782TestDomain = "TEST"

// DefaultTestTarget is the operator-documented probe target for zone health checks.
func DefaultTestTarget(zone, kind string) string {
	if kind == "ipv4" || kind == "ipv6" {
		return "127.0.0.2" // RFC 5782 section 5 (IPv4 test entry)
	}
	zone = strings.Trim(strings.ToLower(strings.TrimSpace(zone)), ".")
	if target, ok := domainTestTargets[zone]; ok {
		return target
	}
	return rfc5782TestDomain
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
