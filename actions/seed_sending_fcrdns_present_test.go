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

func TestSeedSendingIsIPv4TranslatedRejectsMappedIPv4(t *testing.T) {
	if seedSendingIsIPv4Translated(netip.MustParseAddr("::ffff:93.184.216.1")) {
		t.Fatal("IPv4-mapped addresses are not translated form")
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

func TestSeedSendingOverrideFCrDNSDetailIgnoresNonSkippedResults(t *testing.T) {
	result := models.IPReverseDNSResult{
		Address: "::ffff:0:93.184.216.5",
		Status:  "error",
	}
	if got := seedSendingOverrideFCrDNSDetail(result); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestSeedSendingOverrideFCrDNSDetailIgnoresInvalidAddress(t *testing.T) {
	result := models.IPReverseDNSResult{
		Address:  " not-valid ",
		Status:   "skipped",
		SkipKind: "reserved",
	}
	if got := seedSendingOverrideFCrDNSDetail(result); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestSeedSendingOverrideFCrDNSDetailIgnoresReservedNonTranslated(t *testing.T) {
	result := models.IPReverseDNSResult{
		Address:  "2620:0:862:ed1a::1",
		Status:   "skipped",
		SkipKind: "reserved",
	}
	if got := seedSendingOverrideFCrDNSDetail(result); got != "" {
		t.Fatalf("got %q", got)
	}
}
