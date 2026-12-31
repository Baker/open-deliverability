package actions

import (
	"testing"

	"app/dnsbl"
	"app/models"
)

func TestListScopeHintUCEPROTECT(t *testing.T) {
	if listScopeHint("UCEPROTECT Level 2") == "" || listScopeHint("UCEPROTECT Level 3") == "" {
		t.Fatal("expected scope hints for UCEPROTECT L2/L3")
	}
	if listScopeHint("Spamhaus ZEN") != "" {
		t.Fatal("unexpected hint for ordinary list")
	}
}

func TestErrorCategoryLabelPlain(t *testing.T) {
	timeout := "timeout"
	got := errorCategoryLabel(&timeout)
	if got != "Timed out" {
		t.Fatalf("got %q", got)
	}
	refused := "refused_or_blocked"
	if errorCategoryLabel(&refused) != "Query refused or blocked" {
		t.Fatal("refused label")
	}
	if errorCategoryLabel(nil) != "Lookup failed" {
		t.Fatal("nil category")
	}
}

func TestListsForKindSelection(t *testing.T) {
	domain := []models.Blocklist{{Kind: "domain"}}
	ipv4 := []models.Blocklist{{Kind: "ipv4"}}
	ipv6 := []models.Blocklist{{Kind: "ipv6"}}
	if len(listsForKind(domain, ipv4, ipv6, "domain")) != 1 {
		t.Fatal("domain lists")
	}
	if len(listsForKind(domain, ipv4, ipv6, "ipv6")) != 1 {
		t.Fatal("ipv6 lists")
	}
	if listsForKind(domain, ipv4, ipv6, "unknown") != nil {
		t.Fatal("unknown kind")
	}
}

func TestHostLinkBlocklistRollup(t *testing.T) {
	if hostLinkBlocklistStatus([]models.SeedLinkListing{{Status: dnsbl.Listed}}) != "listed" {
		t.Fatal("listed")
	}
	if hostLinkBlocklistStatus([]models.SeedLinkListing{
		{Status: dnsbl.Error}, {Status: dnsbl.Clean},
	}) != "incomplete" {
		t.Fatal("incomplete")
	}
}
