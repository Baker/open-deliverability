package actions

import (
	"net/netip"
	"strings"

	"app/dnsbl"
	"app/models"
)

const seedSendingTranslatedSkipDetail = "This address isn't a public sending IP."

func seedSendingOverrideFCrDNSDetail(result models.IPReverseDNSResult) string {
	if result.Status != string(dnsbl.FCrDNSSkipped) {
		return ""
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(result.Address))
	if err != nil || !addr.IsValid() {
		return ""
	}
	if result.SkipKind == "reserved" && seedSendingIsIPv4Translated(addr) {
		return seedSendingTranslatedSkipDetail
	}
	return ""
}

// seedSendingIsIPv4Translated matches dnsbl IPv4-translated (::ffff:0:0:0/96) addresses skipped as reserved.
func seedSendingIsIPv4Translated(addr netip.Addr) bool {
	if !addr.Is6() || addr.Is4In6() {
		return false
	}
	prefix, err := netip.ParsePrefix("::ffff:0:0:0/96")
	return err == nil && prefix.Contains(addr)
}
