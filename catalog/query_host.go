package catalog

import (
	"fmt"
	"net/netip"
	"strings"
)

// QueryHost builds the DNSBL lookup name for zone-health and monitor lookups.
// Unlike dnsbl.Host, IPv6-mapped test addresses (RFC 5782 ::FFFF:7F00:2) stay
// in the IPv6 reverse-nibble form instead of being unmapped to IPv4.
func QueryHost(kind, zone, target string) (string, error) {
	zone = strings.Trim(strings.ToLower(strings.TrimSpace(zone)), ".")
	target = strings.TrimSpace(target)
	if zone == "" || target == "" {
		return "", fmt.Errorf("dnsbl: missing zone or target")
	}

	switch kind {
	case "ipv4":
		addr, err := netip.ParseAddr(target)
		if err != nil {
			return "", err
		}
		addr = addr.Unmap()
		if !addr.Is4() {
			return "", fmt.Errorf("dnsbl: %s does not match ipv4", addr)
		}
		reversed, err := reverseQueryIP(addr)
		if err != nil {
			return "", err
		}
		return reversed + "." + zone, nil
	case "ipv6":
		addr, err := netip.ParseAddr(target)
		if err != nil {
			return "", err
		}
		if addr.Is4() || !addr.Is6() {
			return "", fmt.Errorf("dnsbl: %s does not match ipv6", addr)
		}
		reversed, err := reverseQueryIP(addr)
		if err != nil {
			return "", err
		}
		return reversed + "." + zone, nil
	case "domain":
		return strings.Trim(strings.ToLower(target), ".") + "." + zone, nil
	default:
		return "", fmt.Errorf("dnsbl: unknown kind %s", kind)
	}
}

// ValidateTestTarget reports whether a saved test target fits the list kind.
func ValidateTestTarget(kind, target string) error {
	target = strings.TrimSpace(target)
	switch kind {
	case "ipv4", "ipv6":
		if _, err := QueryHost(kind, "example.com", target); err != nil {
			return fmt.Errorf("The :attribute must be a valid %s address for this list.", kind)
		}
	case "domain":
		if !domainTestHostname(target) {
			return fmt.Errorf("The :attribute must be a valid DNS name.")
		}
	default:
		return fmt.Errorf("The :attribute must match the list kind.")
	}
	return nil
}

func domainTestHostname(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" || len(value) > 253 || !strings.Contains(value, ".") || strings.Contains(value, "..") {
		return false
	}
	for label := range strings.SplitSeq(value, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
				return false
			}
		}
	}
	return true
}

func reverseQueryIP(addr netip.Addr) (string, error) {
	if addr.Is4() {
		b := addr.As4()
		return fmt.Sprintf("%d.%d.%d.%d", b[3], b[2], b[1], b[0]), nil
	}
	if !addr.Is6() {
		return "", fmt.Errorf("dnsbl: unsupported address %s", addr)
	}
	b := addr.As16()
	parts := make([]string, 0, 32)
	for i := len(b) - 1; i >= 0; i-- {
		parts = append(parts, fmt.Sprintf("%x", b[i]&0x0f), fmt.Sprintf("%x", b[i]>>4))
	}
	return strings.Join(parts, "."), nil
}