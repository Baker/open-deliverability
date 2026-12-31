package actions

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"app/models"
)

func TestLinkHostHTMLOnlyLowercasesHost(t *testing.T) {
	t.Parallel()
	html := `<html><body><a href="https://Track.Example.com/x?token=secret">x</a></body></html>`
	got := ExtractSeedLinkHosts("ada@news.example.com", "", html)
	if len(got.Hosts) != 1 || got.Hosts[0].Host != "track.example.com" {
		t.Fatalf("got %#v, want track.example.com", got.Hosts)
	}
}

func TestLinkHostTextBeyondPreviewWindow(t *testing.T) {
	t.Parallel()
	padding := strings.Repeat("x", 2100)
	text := padding + " https://late.example.com/path "
	got := ExtractSeedLinkHosts("ada@example.com", text, "")
	if len(got.Hosts) != 1 || got.Hosts[0].Host != "late.example.com" {
		t.Fatalf("got %#v, want late.example.com", got.Hosts)
	}
}

func TestLinkHostDedupPortsUserinfoTrailingDotsIDN(t *testing.T) {
	t.Parallel()
	text := strings.Join([]string{
		"https://user:secret@HOST.EXAMPLE.COM.:8443/a",
		"https://host.example.com/b",
		"https://www.münchen.de/c",
	}, " ")
	got := ExtractSeedLinkHosts("ada@example.com", text, "")
	if len(got.Hosts) != 2 {
		t.Fatalf("hosts %#v", got.Hosts)
	}
	if got.Hosts[0].Host != "host.example.com" || got.Hosts[0].Count != 2 {
		t.Fatalf("host.example.com count: %#v", got.Hosts[0])
	}
	if got.Hosts[1].Host != "www.xn--mnchen-3ya.de" {
		t.Fatalf("idn punycode: %q", got.Hosts[1].Host)
	}
}

func TestLinkHostExclusions(t *testing.T) {
	t.Parallel()
	html := `<a href="mailto:a@b.com">m</a>
<a href="javascript:alert(1)">j</a>
<a href="data:text/plain,x">d</a>
<a href="tel:+1">t</a>
<a href="/relative">r</a>
<a href="https://localhost/x">l</a>
<a href="https://127.0.0.1/x">loop</a>
<a href="https://10.0.0.1/x">priv</a>
<a href="https://169.254.1.1/x">linklocal</a>
<a href="https://[::1]/x">v6loop</a>
<a href="https://[fe80::1]/x">v6link</a>`
	got := ExtractSeedLinkHosts("ada@example.com", "", html)
	if len(got.Hosts) != 0 {
		t.Fatalf("expected no hosts, got %#v", got.Hosts)
	}
}

func TestLinkHostPublicIPStoredWithFlag(t *testing.T) {
	t.Parallel()
	got := ExtractSeedLinkHosts("ada@example.com", "https://8.8.8.8/dns", "")
	if len(got.Hosts) != 1 || !got.Hosts[0].IsIP || got.Hosts[0].Host != "8.8.8.8" {
		t.Fatalf("got %#v", got.Hosts)
	}
	if got.Hosts[0].SameOrgAsFrom {
		t.Fatal("IP should not be marked same org")
	}
}

func TestLinkHostOrgLabelingInformational(t *testing.T) {
	t.Parallel()
	html := `<a href="https://news.example.co.uk/a">same</a><a href="https://cdn.other.com/b">other</a>`
	got := ExtractSeedLinkHosts("ada@mail.example.co.uk", "", html)
	if len(got.Hosts) != 2 {
		t.Fatalf("hosts %#v", got.Hosts)
	}
	if !got.Hosts[0].SameOrgAsFrom || got.Hosts[1].SameOrgAsFrom {
		t.Fatalf("same/other flags: %#v", got.Hosts)
	}
}

func TestLinkHostCapFiftyWithOmitted(t *testing.T) {
	t.Parallel()
	var parts []string
	for i := range 51 {
		parts = append(parts, "https://host"+strconv.Itoa(i)+".example.com/")
	}
	got := ExtractSeedLinkHosts("ada@example.com", strings.Join(parts, " "), "")
	if len(got.Hosts) != 50 || got.Omitted != 1 {
		t.Fatalf("cap: len=%d omitted=%d", len(got.Hosts), got.Omitted)
	}
}

func TestDiagnosticsJSONNeverStoresPathsOrQueries(t *testing.T) {
	t.Parallel()
	html := `<a href="https://track.example.com/dir/file?q=1#frag">x</a>`
	diag := BuildSeedDiagnostics("ada@example.com", "https://text.example.com/a?b=2", html)
	raw, err := json.Marshal(diag)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, forbidden := range []string{"token", "?", "query", "/dir", "file", "html", "<a", "https://", "http://"} {
		if strings.Contains(s, forbidden) {
			t.Fatalf("stored JSON contains %q: %s", forbidden, s)
		}
	}
}

func TestTruncateUTF8BytesRespectsRuneBoundary(t *testing.T) {
	t.Parallel()
	// 3 bytes per 日; cut at 4 should back up to 3, not split a rune.
	s := strings.Repeat("日", 3)
	out := truncateUTF8Bytes(s, 4)
	if len(out) != 3 || out != "日" {
		t.Fatalf("len = %d, out = %q", len(out), out)
	}
}

func TestLinkHostRejectsBareRelativeSegment(t *testing.T) {
	t.Parallel()
	got := ExtractSeedLinkHosts("a@example.com", "see //not-a-host/path", "")
	if len(got.Hosts) != 0 {
		t.Fatalf("hosts %#v", got.Hosts)
	}
}

func TestLinkHostIPv6PublicStored(t *testing.T) {
	t.Parallel()
	got := ExtractSeedLinkHosts("a@example.com", "", `<a href="https://[2001:db8::1]/x">`)
	if len(got.Hosts) != 1 || !got.Hosts[0].IsIP || got.Hosts[0].Host != "2001:db8::1" {
		t.Fatalf("hosts %#v", got.Hosts)
	}
}

func TestLinkHostAreaTagAndProtocolRelative(t *testing.T) {
	t.Parallel()
	html := `<area href="//cdn.example.com/x"><a href="ftp://files.example.com/y">z</a>`
	got := ExtractSeedLinkHosts("a@example.com", "", html)
	if len(got.Hosts) != 1 || got.Hosts[0].Host != "cdn.example.com" {
		t.Fatalf("hosts %#v", got.Hosts)
	}
}

func TestLinkHostRejectsBareHostnameWithoutScheme(t *testing.T) {
	t.Parallel()
	got := ExtractSeedLinkHosts("a@example.com", "visit example.com/path", "")
	if len(got.Hosts) != 0 {
		t.Fatalf("bare host: %#v", got.Hosts)
	}
}

func TestLinkHostRejectsEmbeddedProtocolRelative(t *testing.T) {
	t.Parallel()
	got := ExtractSeedLinkHosts("a@example.com", "abc//def.example.com", "")
	if len(got.Hosts) != 0 {
		t.Fatalf("hosts %#v", got.Hosts)
	}
}

func TestLinkHostRejectsObfuscatedIPv4Literals(t *testing.T) {
	t.Parallel()
	for _, href := range []string{
		"https://127.1/x",
		"https://0177.0.0.1/y",
		"https://0x7f.1/z",
	} {
		got := ExtractSeedLinkHosts("a@example.com", "", `<a href="`+href+`">`)
		if len(got.Hosts) != 0 {
			t.Fatalf("%s: hosts %#v", href, got.Hosts)
		}
	}
}

func TestLinkHostTextIPv6URLPreservesBracketedHost(t *testing.T) {
	t.Parallel()
	got := ExtractSeedLinkHosts("a@example.com", "see https://[2001:db8::1]:8443/x end", "")
	if len(got.Hosts) != 1 || !got.Hosts[0].IsIP || got.Hosts[0].Host != "2001:db8::1" {
		t.Fatalf("hosts %#v", got.Hosts)
	}
}

func TestLinkHostTextIPv6StopsAtWhitespaceInsideBracket(t *testing.T) {
	t.Parallel()
	got := ExtractSeedLinkHosts("a@example.com", "https://[2001:db8::1 path", "")
	if len(got.Hosts) != 0 {
		t.Fatalf("unclosed bracket hosts %#v", got.Hosts)
	}
}

func TestLinkHostProtocolRelativeIPv6Literal(t *testing.T) {
	t.Parallel()
	got := ExtractSeedLinkHosts("a@example.com", "//[2001:db8::3]/x", "")
	if len(got.Hosts) != 1 || !got.Hosts[0].IsIP || got.Hosts[0].Host != "2001:db8::3" {
		t.Fatalf("hosts %#v", got.Hosts)
	}
}

func TestLinkHostUnclosedBracketDoesNotBlockNextURL(t *testing.T) {
	t.Parallel()
	body := "https://[2001:db8::1 broken text //[2001:db8::3]/path"
	got := ExtractSeedLinkHosts("a@example.com", body, "")
	if len(got.Hosts) != 1 || got.Hosts[0].Host != "2001:db8::3" {
		t.Fatalf("hosts %#v", got.Hosts)
	}
}

func TestLinkHostTwoPartIPv4ShorthandPublicIP(t *testing.T) {
	t.Parallel()
	got := ExtractSeedLinkHosts("a@example.com", "visit http://123.45/page", "")
	if len(got.Hosts) != 1 || !got.Hosts[0].IsIP || got.Hosts[0].Host != "123.0.0.45" {
		t.Fatalf("hosts %#v", got.Hosts)
	}
}

func TestLinkHostRejectsLeadingEmptyLabelHostname(t *testing.T) {
	t.Parallel()
	got := ExtractSeedLinkHosts("a@example.com", "", `<a href="https://..example.com/x">`)
	if len(got.Hosts) != 0 {
		t.Fatalf("hosts %#v", got.Hosts)
	}
}

func TestLinkHostProtocolRelativeAtLineStartAndPunctuation(t *testing.T) {
	t.Parallel()
	got := ExtractSeedLinkHosts("a@example.com", "//cdn.example.com/x", "")
	if len(got.Hosts) != 1 || got.Hosts[0].Host != "cdn.example.com" {
		t.Fatalf("hosts %#v", got.Hosts)
	}
	got2 := ExtractSeedLinkHosts("a@example.com", "(//punct.example.net/y)", "")
	if len(got2.Hosts) != 1 || got2.Hosts[0].Host != "punct.example.net" {
		t.Fatalf("punct hosts %#v", got2.Hosts)
	}
}

func TestLinkHostThreePartIPv4LiteralAndDottedDecimal(t *testing.T) {
	t.Parallel()
	got := ExtractSeedLinkHosts("a@example.com", "", `<a href="https://8.8.4.4/dns">`)
	if len(got.Hosts) != 1 || got.Hosts[0].Host != "8.8.4.4" || !got.Hosts[0].IsIP {
		t.Fatalf("four-part hosts %#v", got.Hosts)
	}
	// 8*16777216+8*65536+8*256+8 = 134744072
	got2 := ExtractSeedLinkHosts("a@example.com", "", `<a href="https://134744072">`)
	if len(got2.Hosts) != 1 || got2.Hosts[0].Host != "8.8.8.8" {
		t.Fatalf("dotted-decimal hosts %#v", got2.Hosts)
	}
	got3 := ExtractSeedLinkHosts("a@example.com", "", `<a href="https://93.184.216">`)
	if len(got3.Hosts) != 1 || got3.Hosts[0].Host != "93.184.0.216" || !got3.Hosts[0].IsIP {
		t.Fatalf("three-part hosts %#v", got3.Hosts)
	}
	got5 := ExtractSeedLinkHosts("a@example.com", "", `<a href="https://8.8.2056">`)
	if len(got5.Hosts) != 1 || got5.Hosts[0].Host != "8.8.8.8" || !got5.Hosts[0].IsIP {
		t.Fatalf("three-part compact hosts %#v", got5.Hosts)
	}
	got4 := ExtractSeedLinkHosts("a@example.com", "", `<a href="https://256.0.0.1">`)
	if len(got4.Hosts) != 0 {
		t.Fatalf("invalid octet hosts %#v", got4.Hosts)
	}
}

func TestPresentSeedLinkHostsStates(t *testing.T) {
	t.Parallel()
	if got := PresentSeedLinkHosts(nil); got["recorded"] != false {
		t.Fatalf("nil: %#v", got)
	}
	missing := models.SeedTestDiagnostics{Version: 1}
	if got := PresentSeedLinkHosts(&missing); got["recorded"] != false {
		t.Fatalf("missing link_hosts: %#v", got)
	}
	empty := BuildSeedDiagnostics("a@b.com", "no urls", "")
	if got := PresentSeedLinkHosts(&empty); got["recorded"] != true || len(got["hosts"].([]map[string]any)) != 0 {
		t.Fatalf("empty: %#v", got)
	}
}
