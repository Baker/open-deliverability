package resolvers

import (
	"net/netip"
	"strings"
)

func init() {
	Register(readSpamhausDBL, "dbl.spamhaus.org")
}

// Spamhaus DBL return codes: https://www.spamhaus.org/faq/section/Spamhaus%20DBL
func readSpamhausDBL(status, code string) (string, string) {
	note := spamhausDBLMeaning(code)
	switch note {
	case "query blocked":
		return "error", note
	case "":
		return status, ""
	default:
		return "listed", note
	}
}

func spamhausDBLMeaning(code string) string {
	addr, err := netip.ParseAddr(strings.TrimSpace(code))
	if err != nil || !addr.Is4() {
		return ""
	}
	ip := addr.As4()
	if ip[0] != 127 {
		return ""
	}
	// Blocked / policy responses (also handled in dnsbl.Interpret for 127.255.255.*).
	if ip[1] == 255 && ip[2] == 255 {
		return "query blocked"
	}
	if ip[1] == 0 && ip[2] == 0 && ip[3] == 1 {
		return "query blocked"
	}
	if ip[1] == 0 && ip[2] == 1 && ip[3] == 255 {
		return "query blocked"
	}
	if ip[1] != 0 || ip[2] != 1 {
		return ""
	}
	switch ip[3] {
	case 2:
		return "spam domain"
	case 4:
		return "phishing domain"
	case 5:
		return "malware domain"
	case 6:
		return "botnet command-and-control domain"
	case 102:
		return "abused legitimate spam domain"
	case 103:
		return "abused legitimate phishing domain"
	case 104:
		return "abused legitimate malware domain"
	case 105:
		return "abused legitimate botnet command-and-control domain"
	default:
		return ""
	}
}
