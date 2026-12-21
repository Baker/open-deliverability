package actions

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestParseIPImportExpandsRangeAndSkipsDuplicates(t *testing.T) {
	csv := "address,label\n172.0.10.123/30,edge\n172.0.10.124\n172.0.10.124\nnot-an-ip\n10.0.0.0/15\nbad/range\n"
	parsed, err := ParseIPImport(strings.NewReader(csv), []string{"172.0.10.121"})
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Ready != 4 {
		t.Fatalf("ready = %d rows=%+v", parsed.Ready, parsed.Rows)
	}

	var sawDuplicate, sawExisting, sawInvalid, sawLarge, sawRange bool
	ready := map[string]bool{}
	for _, row := range parsed.Rows {
		switch row.ErrorCategory {
		case CategoryDuplicateInFile:
			sawDuplicate = true
		case CategoryAlreadyMonitored:
			sawExisting = true
		case CategoryInvalidAddress:
			sawInvalid = true
		case CategoryRangeTooLarge:
			sawLarge = true
		case CategoryInvalidRange:
			sawRange = true
		}
		if row.Status == RowReady {
			ready[row.Canonical] = true
			if row.Label != "" && row.Label != "edge" {
				t.Fatalf("label = %q", row.Label)
			}
		}
	}
	if !ready["172.0.10.120"] || !ready["172.0.10.124"] {
		t.Fatalf("ready addresses = %v", ready)
	}
	if ready["172.0.10.121"] {
		t.Fatal("already monitored address was ready")
	}
	if !sawDuplicate || !sawExisting || !sawInvalid || !sawLarge || !sawRange {
		t.Fatalf("categories duplicate=%v existing=%v invalid=%v large=%v range=%v", sawDuplicate, sawExisting, sawInvalid, sawLarge, sawRange)
	}
}

func TestParseIPImportRejectsOversizedFile(t *testing.T) {
	_, err := ParseIPImport(strings.NewReader("10.0.0.0/16\n10.1.0.0/16\n"), nil)
	if err != ErrImportTooLarge {
		t.Fatalf("err = %v", err)
	}
	parsed, err := ParseIPImport(strings.NewReader("10.0.0.0/15\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Ready != 0 || len(parsed.Rows) != 1 || parsed.Rows[0].ErrorCategory != CategoryRangeTooLarge {
		t.Fatalf("parsed = %+v", parsed)
	}
}

func TestParseDomainImportStripsURLAndRejectsBadTLD(t *testing.T) {
	csv := "https://News.Example.com/path?q=1\nnews.example.com\nexample.invalidtld\nlocalhost\n"
	parsed, err := ParseDomainImport(strings.NewReader(csv), nil)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Ready != 1 || parsed.Rows[0].Canonical != "news.example.com" {
		t.Fatalf("parsed = %+v", parsed)
	}
	var duplicate, invalid int
	for _, row := range parsed.Rows {
		if row.ErrorCategory == CategoryDuplicateInFile {
			duplicate++
		}
		if row.ErrorCategory == CategoryInvalidDomain {
			invalid++
		}
	}
	if duplicate != 1 || invalid != 2 {
		t.Fatalf("duplicate=%d invalid=%d rows=%+v", duplicate, invalid, parsed.Rows)
	}
}

func TestNormalizeImportDomain(t *testing.T) {
	got, err := NormalizeImportDomain("HTTPS://Mail.Example.COM:443/inbox")
	if err != nil || got != "mail.example.com" {
		t.Fatalf("got %q err %v", got, err)
	}
	if _, err := NormalizeImportDomain("com"); err == nil {
		t.Fatal("bare tld accepted")
	}
	if _, err := NormalizeImportDomain("co.uk"); err == nil {
		t.Fatal("public suffix accepted")
	}
	for _, raw := range []string{"", "https://", "not a domain", "-bad.example.com", "example..com", "bad!.example.com", "news.example.com:443", "//cdn.example.com/x", "news.example.com/path"} {
		got, err := NormalizeImportDomain(raw)
		if raw == "news.example.com:443" || raw == "//cdn.example.com/x" || raw == "news.example.com/path" {
			if err != nil || got == "" {
				t.Fatalf("%q => %q %v", raw, got, err)
			}
			continue
		}
		if err == nil {
			t.Fatalf("%q accepted as %q", raw, got)
		}
	}
}

func TestDisplayImportValueNormalizesDomainsAndAddresses(t *testing.T) {
	if got := DisplayImportValue(ImportKindDomain, "https://Shop.Example.com/inbox?ref=1", "shop.example.com"); got != "shop.example.com" {
		t.Fatalf("domain = %q", got)
	}
	if got := DisplayImportValue(ImportKindDomain, "Mail.Example.COM", ""); got != "mail.example.com" {
		t.Fatalf("domain fallback = %q", got)
	}
	if got := DisplayImportValue(ImportKindIP, "[2001:db8::2]", "2001:db8::2"); got != "2001:db8::2" {
		t.Fatalf("ipv6 = %q", got)
	}
	if got := DisplayImportValue(ImportKindIP, "::ffff:203.0.113.21", "203.0.113.21"); got != "203.0.113.21" {
		t.Fatalf("mapped = %q", got)
	}
	if got := DisplayImportValue(ImportKindIP, "::ffff:203.0.113.21", ""); got != "203.0.113.21" {
		t.Fatalf("mapped without canonical = %q", got)
	}
	if got := DisplayImportValue(ImportKindIP, "198.51.100.33/30", ""); got != "198.51.100.32/30" {
		t.Fatalf("range = %q", got)
	}
}

func TestParseIPImportAcceptsIPv6AndBlankRows(t *testing.T) {
	csv := "\n,\n2001:db8::1,edge\n,missing\n2001:db8::1\n"
	parsed, err := ParseIPImport(strings.NewReader(csv), []string{"not-an-ip"})
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Ready != 1 || parsed.Rows[0].Canonical != "2001:db8::1" {
		t.Fatalf("parsed = %+v", parsed)
	}
	var unreadable, duplicate bool
	for _, row := range parsed.Rows {
		if row.ErrorCategory == CategoryUnreadableRow {
			unreadable = true
		}
		if row.ErrorCategory == CategoryDuplicateInFile {
			duplicate = true
		}
	}
	if !unreadable || !duplicate {
		t.Fatalf("rows = %+v", parsed.Rows)
	}
	if ImportCategoryLabel("custom") != "custom" || ImportCategoryLabel(CategoryInvalidRange) != "Invalid range" || ImportCategoryLabel(CategoryUnreadableRow) != "Unreadable row" || ImportCategoryLabel(CategoryRangeTooLarge) != "Range too large" || ImportCategoryLabel(CategoryAlreadyMonitored) != "Already monitored" {
		t.Fatal("category labels")
	}
	if _, err := ParseIPImport(strings.NewReader("\"unterminated\n203.0.113.10\n"), nil); err != nil {
		t.Fatal(err)
	}
	parsed, err = ParseIPImport(&onceErrReader{}, nil)
	if err != nil || parsed.Skipped != 1 || len(parsed.Rows) != 1 || parsed.Rows[0].ErrorCategory != CategoryUnreadableRow {
		t.Fatalf("unreadable = %+v err=%v", parsed, err)
	}
	long := strings.Repeat("a", 300)
	parsed, err = ParseDomainImport(strings.NewReader("news.example.com,"+long+"\n"), []string{"not a domain"})
	if err != nil || parsed.Ready != 1 || len(parsed.Rows[0].Label) != 255 {
		t.Fatalf("long label = %+v err=%v", parsed, err)
	}
}

type onceErrReader struct{ failed bool }

func (r *onceErrReader) Read([]byte) (int, error) {
	if r.failed {
		return 0, io.EOF
	}
	r.failed = true
	return 0, errors.New("unreadable")
}
