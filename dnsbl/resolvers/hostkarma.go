package resolvers

import "net/netip"

func init() {
	Register(readHostkarma, "black.junkemailfilter.com", "hostkarma.junkemailfilter.com")
}

// Codes from http://wiki.junkemailfilter.com/index.php/Spam_DNS_Lists.
// Only 127.0.0.2 is a block. The other published codes are whitelist, yellow, brown, or NOBL.
func readHostkarma(status, code string) (string, string) {
	note, block := hostkarmaCode(code)
	if note == "" {
		return status, ""
	}
	if !block {
		status = "clean"
	}
	return status, note
}

func hostkarmaCode(code string) (string, bool) {
	addr, err := netip.ParseAddr(code)
	if err != nil || !addr.Is4() {
		return "", false
	}
	ip := addr.As4()
	if ip[0] != 127 || ip[1] != 0 || ip[2] != 0 {
		return "", false
	}
	switch ip[3] {
	case 1:
		return "whitelist", false
	case 2:
		return "blacklist", true
	case 3:
		return "yellow", false
	case 4:
		return "brown", false
	case 5:
		return "nobl", false
	default:
		return "", false
	}
}
