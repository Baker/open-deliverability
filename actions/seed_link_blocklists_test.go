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
	if got := linkBlocklistListingMeaning("multi.surbl.org", "127.0.0.24", nil); got != "phishing site, malware site" {
		t.Fatalf("surbl combined PH+MW = %q", got)
	}
	if got := linkBlocklistListingMeaning("dbl.spamhaus.org", "127.0.1.2", nil); got != "spam domain" {
		t.Fatalf("dbl meaning = %q", got)
	}
	if got := linkBlocklistListingMeaning("zen.spamhaus.org", "127.0.0.99", nil); got == "" {
		t.Fatal("expected raw zen code fallback")
	}
}

func TestNormalizeSeedLinkListOutcome(t *testing.T) {
	zenListed := normalizeSeedLinkListOutcome("zen.spamhaus.org", dnsbl.Result{Status: dnsbl.Listed, ReturnCode: "127.0.0.4"})
	if zenListed.Status != dnsbl.Listed {
		t.Fatalf("zen without decoder: status=%s", zenListed.Status)
	}
	dblListed := normalizeSeedLinkListOutcome("dbl.spamhaus.org", dnsbl.Result{Status: dnsbl.Listed, ReturnCode: "127.0.1.2"})
	if dblListed.Status != dnsbl.Listed || dblListed.ReturnCode != "127.0.1.2" {
		t.Fatalf("dbl in-set: %#v", dblListed)
	}
	dblBad := normalizeSeedLinkListOutcome("dbl.spamhaus.org", dnsbl.Result{Status: dnsbl.Listed, ReturnCode: "127.0.1.99"})
	if dblBad.Status != dnsbl.Error {
		t.Fatalf("dbl out-of-set: %#v", dblBad)
	}
	uriblUnknown := normalizeSeedLinkListOutcome("multi.uribl.com", dnsbl.Result{Status: dnsbl.Listed, ReturnCode: "127.0.0.16"})
	if uriblUnknown.Status != dnsbl.Error {
		t.Fatalf("uribl undocumented return code should error: %#v", uriblUnknown)
	}
}

func TestSurblDisplayListingNoteBits(t *testing.T) {
	cases := map[string]string{
		"DM":    "disposable mail domain",
		"PH":    "phishing site",
		"MW":    "malware site",
		"CT":    "click tracker domain",
		"ABUSE": "abused spamvertized site",
		"CR":    "cracked site",
	}
	for token, want := range cases {
		if got := displayListingNote("multi.surbl.org", token); got != want {
			t.Fatalf("%s = %q want %q", token, got, want)
		}
	}
	if got := displayListingNote("multi.surbl.org", "PH, MW"); got != "phishing site, malware site" {
		t.Fatalf("combined = %q", got)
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
	if hostLinkBlocklistStatus(nil, false) != "pending" {
		t.Fatal("pending before scan")
	}
	if hostLinkBlocklistStatus(nil, true) != "not_checked" {
		t.Fatal("not_checked after scan with no rows")
	}
	if hostLinkBlocklistStatus([]models.SeedLinkListing{
		{Status: dnsbl.Listed, Blocklist: &models.Blocklist{Name: "UCEPROTECT Level 3"}},
	}, true) != "listed_broader" {
		t.Fatal("listed_broader")
	}
	if hostLinkBlocklistStatus([]models.SeedLinkListing{
		{Status: dnsbl.Listed, Blocklist: &models.Blocklist{Name: "UCEPROTECT Level 2"}},
		{Status: dnsbl.Clean, Blocklist: &models.Blocklist{Name: "Spamhaus ZEN"}},
	}, true) != "listed_broader" {
		t.Fatal("clean major list should not cancel broader-only rollup")
	}
	if hostLinkBlocklistStatus([]models.SeedLinkListing{
		{Status: dnsbl.Listed, Blocklist: &models.Blocklist{Name: "UCEPROTECT Level 2"}},
		{Status: dnsbl.Error, Blocklist: &models.Blocklist{Name: "Spamhaus ZEN"}},
		{Status: dnsbl.Clean, Blocklist: &models.Blocklist{Name: "Spamhaus DBL"}},
	}, true) != "listed_broader" {
		t.Fatal("errors should not cancel broader-only rollup")
	}
	stepsClean := linkBlocklistHostNextSteps("clean", []models.SeedLinkListing{
		{Status: dnsbl.Clean, BlocklistID: 1},
		{Status: dnsbl.Clean, BlocklistID: 2},
	})
	if len(stepsClean) != 1 || stepsClean[0] != "Clean on 2 lists." {
		t.Fatalf("clean host steps = %#v", stepsClean)
	}
	pblNote := "zen:pbl"
	pblCode := "127.0.0.10"
	if hostLinkBlocklistStatus([]models.SeedLinkListing{
		{Status: dnsbl.Clean, Blocklist: &models.Blocklist{Zone: "zen.spamhaus.org"}, Note: &pblNote, ReturnCode: &pblCode},
	}, true) != "clean" {
		t.Fatal("PBL-only zen row should roll up as clean")
	}
	steps := linkBlocklistHostNextSteps("incomplete", []models.SeedLinkListing{
		{Status: dnsbl.Error, BlocklistID: 1},
		{Status: dnsbl.Clean, BlocklistID: 2},
		{Status: dnsbl.Clean, BlocklistID: 2},
	})
	if len(steps) < 2 || steps[len(steps)-1] != "Clean on 1 list." {
		t.Fatalf("incomplete clean count = %#v", steps)
	}
	if linkBlocklistDistinctCleanCount([]models.SeedLinkListing{
		{Status: dnsbl.Clean, BlocklistID: 1},
		{Status: dnsbl.Clean, BlocklistID: 1},
		{Status: dnsbl.Clean, BlocklistID: 2},
	}) != 2 {
		t.Fatal("distinct clean lists")
	}
}
