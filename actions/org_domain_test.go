package actions

import "testing"

func TestOrganizationalDomainCoUK(t *testing.T) {
	got, err := OrganizationalDomain("news.example.co.uk")
	if err != nil {
		t.Fatal(err)
	}
	if got != "example.co.uk" {
		t.Fatalf("got %q, want example.co.uk", got)
	}
}

func TestOrganizationalDomainNormalization(t *testing.T) {
	got, err := OrganizationalDomain("  NEWS.Example.Co.Uk. ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "example.co.uk" {
		t.Fatalf("got %q", got)
	}
	got, err = OrganizationalDomain("Ada <ada@news.example.co.uk>")
	if err != nil {
		t.Fatal(err)
	}
	if got != "example.co.uk" {
		t.Fatalf("email form got %q", got)
	}
}

func TestOrganizationalDomainDistinctOrgDomains(t *testing.T) {
	a, err := OrganizationalDomain("mail.example.co.uk")
	if err != nil {
		t.Fatal(err)
	}
	b, err := OrganizationalDomain("mail.other.co.uk")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatalf("example.co.uk and other.co.uk should differ, both %q", a)
	}
}

func TestOrganizationalDomainIPInvalid(t *testing.T) {
	for _, host := range []string{"203.0.113.10", "[203.0.113.1]", "not a domain", ""} {
		if _, err := OrganizationalDomain(host); err == nil {
			t.Fatalf("expected error for %q", host)
		}
	}
}

func TestOrganizationalDomainIDNAEquivalence(t *testing.T) {
	unicode, err := OrganizationalDomain("bücher.example")
	if err != nil {
		t.Fatal(err)
	}
	puny, err := OrganizationalDomain("xn--bcher-kva.example")
	if err != nil {
		t.Fatal(err)
	}
	if unicode != puny {
		t.Fatalf("unicode %q puny %q", unicode, puny)
	}
	if unicode != "xn--bcher-kva.example" {
		t.Fatalf("got %q", unicode)
	}
}

func TestOrganizationalDomainApex(t *testing.T) {
	got, err := OrganizationalDomain("example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got != "example.com" {
		t.Fatalf("got %q", got)
	}
}

func TestNormalizeDomainHostTrailingDot(t *testing.T) {
	got := normalizeDomainHost("Example.COM.")
	if got != "example.com" {
		t.Fatalf("got %q", got)
	}
}
