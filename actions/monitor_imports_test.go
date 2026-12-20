package actions

import (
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
}
