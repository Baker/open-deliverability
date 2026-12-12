package resolvers

import "net/netip"

func init() {
	Register(readAbusix,
		"black.mail.abusix.zone",
		"exploit.mail.abusix.zone",
		"dynamic.mail.abusix.zone",
		"authbl.mail.abusix.zone",
		"dblack.mail.abusix.zone",
	)
}

// Codes from https://docs.abusix.com/docs/abusix-mail/production-zones.
// 127.0.0.4 is the exploit code. The auth list is a 12-hour cut of that same data.
func readAbusix(status, code string) (string, string) {
	note := abusixNote(code)
	if note == "" {
		return status, ""
	}
	return status, note
}

func abusixNote(code string) string {
	addr, err := netip.ParseAddr(code)
	if err != nil || !addr.Is4() {
		return ""
	}
	ip := addr.As4()
	if ip[0] != 127 || ip[1] != 0 {
		return ""
	}
	switch ip[2] {
	case 0:
		switch ip[3] {
		case 2:
			return "trap"
		case 3:
			return "low reputation"
		case 4:
			return "exploit"
		case 11:
			return "generic reverse DNS"
		case 12:
			return "no reverse DNS"
		case 200:
			return "manual"
		}
	case 1:
		switch ip[3] {
		case 1:
			return "message body"
		case 2:
			return "new domain"
		case 3:
			return "short link"
		}
	}
	return ""
}
