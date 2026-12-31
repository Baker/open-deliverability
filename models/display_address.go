package models

import "net/netip"

// DisplayMonitorAddress formats a stored monitor IP for the UI (IPv4-mapped IPv6 → dotted IPv4).
func DisplayMonitorAddress(addr string) string {
	parsed, err := netip.ParseAddr(addr)
	if err != nil {
		return addr
	}
	return parsed.Unmap().String()
}
