package actions

import (
	"net/netip"
	"testing"

	"app/models"
)

func TestSeedSendingOverrideFCrDNSDetailTranslated(t *testing.T) {
	addr := "::ffff:0:93.184.216.5"
	result := models.IPReverseDNSResult{
		Address:  addr,
		Status:   "skipped",
		SkipKind: "reserved",
	}
	if got := seedSendingOverrideFCrDNSDetail(result); got != seedSendingTranslatedSkipDetail {
		t.Fatalf("got %q", got)
	}
	if !seedSendingIsIPv4Translated(netip.MustParseAddr(addr)) {
		t.Fatal("expected translated")
	}
}

func TestSeedSendingOverrideFCrDNSDetailIgnoresOtherReserved(t *testing.T) {
	result := models.IPReverseDNSResult{
		Address:  "100::64",
		Status:   "skipped",
		SkipKind: "reserved",
	}
	if got := seedSendingOverrideFCrDNSDetail(result); got != "" {
		t.Fatalf("got %q", got)
	}
}
