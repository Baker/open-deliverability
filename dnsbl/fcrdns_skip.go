package dnsbl

import "net/netip"

// fcrdnsSkipKind classifies monitored IPs we do not query for PTR / forward-confirmed rDNS.
//
// RFC and registry references (IANA IPv4/IPv6 special-purpose registries, RFC 6890):
//   - RFC 2544: 198.18.0.0/15 benchmarking
//   - RFC 7535 / RFC 7723: 192.0.0.9 and 192.0.0.10 remain checked (anycast); rest of 192.0.0.0/24 skipped
//   - RFC 7526: 192.88.99.0/24 deprecated 6to4 relay
//   - RFC 5180: 2001:2::/48 benchmarking
//   - RFC 9637: 3fff::/20 documentation
//   - RFC 6666: 100::/64 discard
//   - RFC 3879: fec0::/10 deprecated site-local
//   - RFC 4291: ::/96 deprecated IPv4-compatible (excluding :: and ::1, handled as unspecified/loopback)
func fcrdnsSkipKind(addr netip.Addr) (kind string, skip bool) {
	if isIPv4Translated(addr) {
		return "non-public", true
	}
	addr = addr.Unmap()
	if !addr.IsValid() || addr.IsUnspecified() {
		return "unspecified", true
	}
	if addr.IsLoopback() {
		return "loopback", true
	}
	if addr.IsLinkLocalUnicast() {
		return "link-local", true
	}
	if addr.IsMulticast() {
		return "multicast", true
	}
	if addr.Is4() {
		if isIPv4ThisNetwork(addr) {
			return "this-network", true
		}
		if isIPv4Broadcast(addr) {
			return "broadcast", true
		}
		if isIPv4Reserved(addr) {
			return "reserved", true
		}
		if isIPv4Benchmarking(addr) {
			return "benchmarking", true
		}
		if isIPv4IETFProtocolBlock(addr) {
			return "reserved", true
		}
		if isIPv4Deprecated6to4Relay(addr) {
			return "reserved", true
		}
		if isIPv4Documentation(addr) {
			return "documentation", true
		}
		if isCGNAT(addr) {
			return "cgnat", true
		}
	}
	if addr.IsPrivate() {
		return "private", true
	}
	if addr.Is6() {
		if isIPv6WellKnownPrefix(addr) {
			return "reserved", true
		}
		if isIPv6Documentation(addr) || isIPv6Documentation3fff(addr) {
			return "documentation", true
		}
		if isIPv6Benchmarking(addr) {
			return "benchmarking", true
		}
		if isIPv6Discard(addr) || isIPv6ExtendedDiscard(addr) {
			return "reserved", true
		}
		if isIPv6ORCHID(addr) {
			return "reserved", true
		}
		if isIPv6SegmentRouting(addr) {
			return "reserved", true
		}
		if isIPv6SiteLocal(addr) {
			return "non-public", true
		}
		if isIPv6IPv4CompatibleDeprecated(addr) {
			return "reserved", true
		}
	}
	return "", false
}

// isIPv4Translated reports RFC 6052 / SIIT IPv4-translated addresses (::ffff:0:a.b.c.d),
// not IPv4-mapped (::ffff:a.b.c.d). Mapped addresses are unmapped and checked as IPv4.
func isIPv4Translated(addr netip.Addr) bool {
	if !addr.Is6() || addr.Is4In6() {
		return false
	}
	prefix, err := netip.ParsePrefix("::ffff:0:0:0/96")
	return err == nil && prefix.Contains(addr)
}

func isIPv6WellKnownPrefix(addr netip.Addr) bool {
	prefix, err := netip.ParsePrefix("64:ff9b:1::/48")
	return err == nil && prefix.Contains(addr)
}

func isIPv6ExtendedDiscard(addr netip.Addr) bool {
	prefix, err := netip.ParsePrefix("100:0:0:1::/64")
	return err == nil && prefix.Contains(addr)
}

func isIPv6ORCHID(addr netip.Addr) bool {
	prefix, err := netip.ParsePrefix("2001:10::/28")
	return err == nil && prefix.Contains(addr)
}

func isIPv6SegmentRouting(addr netip.Addr) bool {
	prefix, err := netip.ParsePrefix("5f00::/16")
	return err == nil && prefix.Contains(addr)
}

func isIPv4Benchmarking(addr netip.Addr) bool {
	prefix, err := netip.ParsePrefix("198.18.0.0/15")
	return err == nil && prefix.Contains(addr)
}

func isIPv4IETFProtocolBlock(addr netip.Addr) bool {
	if addr == netip.MustParseAddr("192.0.0.9") || addr == netip.MustParseAddr("192.0.0.10") {
		return false
	}
	prefix, err := netip.ParsePrefix("192.0.0.0/24")
	return err == nil && prefix.Contains(addr)
}

func isIPv4Deprecated6to4Relay(addr netip.Addr) bool {
	prefix, err := netip.ParsePrefix("192.88.99.0/24")
	return err == nil && prefix.Contains(addr)
}

func isIPv6Benchmarking(addr netip.Addr) bool {
	prefix, err := netip.ParsePrefix("2001:2::/48")
	return err == nil && prefix.Contains(addr)
}

func isIPv6Documentation3fff(addr netip.Addr) bool {
	prefix, err := netip.ParsePrefix("3fff::/20")
	return err == nil && prefix.Contains(addr)
}

func isIPv6Discard(addr netip.Addr) bool {
	prefix, err := netip.ParsePrefix("100::/64")
	return err == nil && prefix.Contains(addr)
}

func isIPv6SiteLocal(addr netip.Addr) bool {
	prefix, err := netip.ParsePrefix("fec0::/10")
	return err == nil && prefix.Contains(addr)
}

func isIPv6IPv4CompatibleDeprecated(addr netip.Addr) bool {
	if addr.IsUnspecified() || addr.IsLoopback() {
		return false
	}
	prefix, err := netip.ParsePrefix("::/96")
	return err == nil && prefix.Contains(addr)
}
