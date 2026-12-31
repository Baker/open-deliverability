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

func TestLinkBlocklistSortAndPlainLanguage(t *testing.T) {
	major := models.SeedLinkListing{Blocklist: &models.Blocklist{Name: "Spamhaus DBL"}}
	broader := models.SeedLinkListing{Blocklist: &models.Blocklist{Name: "UCEPROTECT Level 2"}}
	if linkBlocklistListRank(major) >= linkBlocklistListRank(broader) {
		t.Fatal("major list should sort before UCEPROTECT L2")
	}
	if got := displayListingNote("multi.surbl.org", "PH"); got != "phishing site" {
		t.Fatalf("surbl PH = %q", got)
	}
	if got := linkBlocklistListingMeaning("dbl.spamhaus.org", "127.0.1.2", nil); got != "spam domain" {
		t.Fatalf("dbl meaning = %q", got)
	}
	if got := linkBlocklistListingMeaning("zen.spamhaus.org", "127.0.0.99", nil); got == "" {
		t.Fatal("expected raw zen code fallback")
	}
}

func TestHostLinkBlocklistRollup(t *testing.T) {
	if hostLinkBlocklistStatus([]models.SeedLinkListing{{Status: dnsbl.Listed}}, true) != "listed" {
		t.Fatal("listed")
	}
	if hostLinkBlocklistStatus([]models.SeedLinkListing{
		{Status: dnsbl.Error}, {Status: dnsbl.Clean},
	}, true) != "incomplete" {
		t.Fatal("incomplete")
	}
	if hostLinkBlocklistStatus(nil, false) != "not_checked" {
		t.Fatal("not_checked")
	}
	if hostLinkBlocklistStatus([]models.SeedLinkListing{
		{Status: dnsbl.Listed, Blocklist: &models.Blocklist{Name: "UCEPROTECT Level 3"}},
	}, true) != "listed_broader" {
		t.Fatal("listed_broader")
	}
	steps := linkBlocklistHostNextSteps("clean", []models.SeedLinkListing{{Status: dnsbl.Clean}, {Status: dnsbl.Clean}})
	if len(steps) != 1 || steps[0] != "Clean on 2 lists." {
		t.Fatalf("clean steps = %#v", steps)
	}
}
