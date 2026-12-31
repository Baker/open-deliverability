package catalog

import (
	"fmt"
	"net/netip"
	"strings"
)

// IsNegativeProbeTarget reports targets reserved for must-not-be-listed checks.
func IsNegativeProbeTarget(target string) bool {
	target = strings.TrimSpace(target)
	if strings.EqualFold(target, rfc5782InvalidDomain) {
		return true
	}
	if target == rfc5782IPv4Negative {
		return true
	}
	addr, err := netip.ParseAddr(target)
	if err != nil {
		return false
	}
	if addr.Unmap().Compare(netip.MustParseAddr("127.0.0.1")) == 0 {
		return true
	}
	return false
}

// ValidateTestTarget reports whether a saved test target fits the list kind.
func ValidateTestTarget(kind, target string) error {
	target = strings.TrimSpace(target)
	if IsNegativeProbeTarget(target) {
		return fmt.Errorf("The test target must not be a must-not-be-listed probe (for example 127.0.0.1, ::ffff:7f00:1, or INVALID).")
	}
	switch kind {
	case "ipv4":
		if _, err := QueryHost(kind, "example.com", target); err != nil {
			return fmt.Errorf("The test target must be an IPv4 address for this list.")
		}
	case "ipv6":
		if _, err := QueryHost(kind, "example.com", target); err != nil {
			return fmt.Errorf("The test target must be an IPv6 address for this list.")
		}
	case "domain":
		if !domainTestHostname(target) {
			return fmt.Errorf("The test target must be a domain name for this list.")
		}
	default:
		return fmt.Errorf("The test target must match the list kind.")
	}
	return nil
}

// RepairTestTarget returns current when valid for kind, otherwise DefaultTestTarget.
func RepairTestTarget(zone, kind, current string) string {
	current = strings.TrimSpace(current)
	if current != "" && ValidateTestTarget(kind, current) == nil {
		return current
	}
	return DefaultTestTarget(zone, kind)
}
