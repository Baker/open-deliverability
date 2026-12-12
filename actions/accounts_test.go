package actions

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestQueryListsDoesNothingWhenNoListIsEnabled(t *testing.T) {
	if got := queryLists(t.Context(), "ipv4", "203.0.113.10", nil); len(got) != 0 {
		t.Fatalf("results = %d", len(got))
	}
}

func TestTriggerAddressRejectsABlankDomain(t *testing.T) {
	if _, err := TriggerAddress("  "); err == nil {
		t.Fatal("expected a missing domain to fail")
	}
	address, err := TriggerAddress("Seed.Test.")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(address, "@seed.test") {
		t.Fatalf("address = %s", address)
	}
}

func TestPreviewTextTruncatesAndDropsInvalidText(t *testing.T) {
	if previewText("  ") != nil {
		t.Fatal("blank preview")
	}
	long := strings.Repeat("é", 2001)
	preview := previewText(long)
	if preview == nil || utf8.RuneCountInString(*preview) != 2000 {
		t.Fatal("preview should keep the first 2000 runes")
	}
	broken := string([]byte{0xff, 0xfe})
	if previewText(broken) != nil {
		t.Fatal("invalid text should be dropped")
	}
}
