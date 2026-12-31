package catalog

import "strings"

// DefaultTestTarget is the operator-documented probe target for zone health checks.
func DefaultTestTarget(zone, kind string) string {
	if kind == "ipv4" || kind == "ipv6" {
		return "127.0.0.2"
	}
	zone = strings.Trim(strings.ToLower(strings.TrimSpace(zone)), ".")
	if target, ok := domainTestTargets[zone]; ok {
		return target
	}
	// RFC 6471 recommends the hostname "test" for RHSBL probes when the operator
	// publishes no dedicated test name.
	return "test"
}

// domainTestTargets are test hostnames named in each list operator's documentation.
var domainTestTargets = map[string]string{
	"dbl.spamhaus.org":           "dbltest.com",    // Spamhaus DBL FAQ
	"multi.surbl.org":            "test.surbl.org", // SURBL documentation
	"multi.uribl.com":            "test.uribl.com", // URIBL lookup documentation
	"uribl.spameatingmonkey.net": "test.spameatingmonkey.net",
	"dbl.0spam.org":              "test.0spam.org",
	"rhsbl.scientificspam.net":   "test.scientificspam.net",
	"bl.fmb.la":                  "test.fmb.la",
	"short.fmb.la":               "test.fmb.la",
	"nsbl.fmb.la":                "test.fmb.la",
	"dnsbl.spfbl.net":            "test.spfbl.net",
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
