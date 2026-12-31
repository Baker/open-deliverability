package actions

import (
	"net"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/idna"

	"app/models"
)

const (
	maxStoredLinkHosts     = 50
	maxLinkExtractBodyByte = 2 << 20 // 2 MiB cap per text/html body during extraction
)

// ExtractSeedLinkHosts scans the full text and HTML bodies (before preview truncation),
// resolves each URL to a checkable host, labels organizational alignment with From,
// and returns at most maxStoredLinkHosts unique hosts in first-seen order.
func ExtractSeedLinkHosts(fromAddress, textBody, htmlBody string) models.SeedLinkHosts {
	fromOrg, _ := OrganizationalDomain(fromAddress)

	textBody = truncateUTF8Bytes(textBody, maxLinkExtractBodyByte)
	htmlBody = truncateUTF8Bytes(htmlBody, maxLinkExtractBodyByte)
	raws := append(extractTextURLs(textBody), extractHTMLHrefs(htmlBody)...)

	type slot struct {
		host          string
		isIP          bool
		sameOrgAsFrom bool
		count         int
	}
	order := make([]string, 0, maxStoredLinkHosts)
	byHost := map[string]*slot{}
	seenUnique := map[string]struct{}{}

	for _, raw := range raws {
		host, isIP, ok := linkHostFromURL(raw)
		if !ok {
			continue
		}
		if existing, ok := byHost[host]; ok {
			existing.count++
			continue
		}
		if _, seen := seenUnique[host]; seen {
			continue
		}
		seenUnique[host] = struct{}{}
		if len(order) >= maxStoredLinkHosts {
			continue
		}
		sameOrg := false
		if !isIP && fromOrg != "" {
			if otherOrg, err := OrganizationalDomain(host); err == nil {
				sameOrg = otherOrg == fromOrg
			}
		}
		byHost[host] = &slot{host: host, isIP: isIP, sameOrgAsFrom: sameOrg, count: 1}
		order = append(order, host)
	}

	out := models.SeedLinkHosts{Hosts: make([]models.SeedLinkHost, 0, len(order))}
	for _, host := range order {
		s := byHost[host]
		out.Hosts = append(out.Hosts, models.SeedLinkHost{
			Host:          s.host,
			Count:         s.count,
			IsIP:          s.isIP,
			SameOrgAsFrom: s.sameOrgAsFrom,
		})
	}
	if omitted := len(seenUnique) - len(order); omitted > 0 {
		out.Omitted = omitted
	}
	return out
}

// BuildSeedDiagnostics records version 1 diagnostics for a new inbound seed test.
func BuildSeedDiagnostics(fromAddress, textBody, htmlBody string) models.SeedTestDiagnostics {
	linkHosts := ExtractSeedLinkHosts(fromAddress, textBody, htmlBody)
	return models.SeedTestDiagnostics{
		Version:   1,
		LinkHosts: &linkHosts,
	}
}

// PresentSeedLinkHosts shapes diagnostics for the seed test page.
func PresentSeedLinkHosts(diagnostics *models.SeedTestDiagnostics) map[string]any {
	if diagnostics == nil || diagnostics.LinkHosts == nil {
		return map[string]any{"recorded": false}
	}
	lh := diagnostics.LinkHosts
	hosts := make([]map[string]any, 0, len(lh.Hosts))
	for _, row := range lh.Hosts {
		hosts = append(hosts, map[string]any{
			"host":             row.Host,
			"count":            row.Count,
			"is_ip":            row.IsIP,
			"same_org_as_from": row.SameOrgAsFrom,
		})
	}
	return map[string]any{
		"recorded": true,
		"hosts":    hosts,
		"omitted":  lh.Omitted,
	}
}

func truncateUTF8Bytes(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	end := maxBytes
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end]
}

// extractHTMLHrefs collects href attributes from <a> and <area> tags only. Image map
// clicks use <area>; ordinary <img src> assets are out of scope for link-host intel.
func extractHTMLHrefs(htmlBody string) []string {
	if strings.TrimSpace(htmlBody) == "" {
		return nil
	}
	z := html.NewTokenizer(strings.NewReader(htmlBody))
	var hrefs []string
	for {
		switch z.Next() {
		case html.ErrorToken:
			return hrefs
		case html.StartTagToken, html.SelfClosingTagToken:
			tok := z.Token()
			if tok.Data != "a" && tok.Data != "area" {
				continue
			}
			for _, attr := range tok.Attr {
				if attr.Key == "href" && attr.Val != "" {
					hrefs = append(hrefs, attr.Val)
				}
			}
		}
	}
}

func extractTextURLs(text string) []string {
	if text == "" {
		return nil
	}
	var urls []string
	lower := strings.ToLower(text)
	i := 0
	for i < len(text) {
		start := -1
		if strings.HasPrefix(lower[i:], "http://") || strings.HasPrefix(lower[i:], "https://") {
			start = i
		} else if strings.HasPrefix(lower[i:], "//") && i+2 < len(text) && text[i+2] != '/' {
			start = i
		}
		if start < 0 {
			i++
			continue
		}
		end := start
		for end < len(text) {
			r, size := utf8.DecodeRuneInString(text[end:])
			if r == utf8.RuneError && size == 1 {
				break
			}
			if unicode.IsSpace(r) || r == '>' || r == '<' || r == '"' || r == '\'' {
				break
			}
			if r == ')' || r == ']' || r == '}' {
				// Trim trailing punctuation common in prose/markdown.
				break
			}
			end += size
		}
		urls = append(urls, text[start:end])
		i = end
	}
	return urls
}

var nonCheckableSchemes = map[string]struct{}{
	"mailto": {}, "javascript": {}, "data": {}, "tel": {},
}

func linkHostFromURL(raw string) (host string, isIP bool, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false, false
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", false, false
	}
	if parsed.Scheme != "" {
		if _, blocked := nonCheckableSchemes[strings.ToLower(parsed.Scheme)]; blocked {
			return "", false, false
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return "", false, false
		}
	}
	host = parsed.Hostname()
	if host == "" {
		return "", false, false
	}
	host = strings.Trim(strings.ToLower(host), ".")
	if ascii, err := idna.ToASCII(host); err == nil && ascii != "" {
		host = strings.ToLower(ascii)
	}
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return "", false, false
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return "", false, false
		}
		return ip.String(), true, true
	}
	if !looksLikeHostname(host) {
		return "", false, false
	}
	return host, false, true
}

func looksLikeHostname(host string) bool {
	if host == "" || strings.Contains(host, "..") {
		return false
	}
	if !strings.Contains(host, ".") && !strings.Contains(host, ":") {
		// Require a dot for domain names (skip bare relative path segments).
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" {
			return false
		}
	}
	return true
}
