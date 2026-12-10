package resolvers

import (
	"net/netip"
	"strings"
)

const (
	blocked = 1
	black   = 2
	grey    = 4
	red     = 8
)

func init() {
	Register(read, "multi.uribl.com", "black.uribl.com")
}

// Bitmask from https://uribl.com/about.shtml. 127.0.0.1 is a blocked query: https://uribl.com/refused.shtml.
func read(status, code string) (string, string) {
	note := meaning(code)
	if note == "query blocked" {
		status = "error"
	}
	return status, note
}

func meaning(code string) string {
	addr, err := netip.ParseAddr(code)
	if err != nil || !addr.Is4() {
		return ""
	}
	ip := addr.As4()
	if ip[0] != 127 || ip[1] != 0 || ip[2] != 0 {
		return ""
	}
	octet := ip[3]
	var names []string
	if octet&black != 0 {
		names = append(names, "black")
	}
	if octet&grey != 0 {
		names = append(names, "grey")
	}
	if octet&red != 0 {
		names = append(names, "red")
	}
	if len(names) > 0 {
		return strings.Join(names, ", ")
	}
	if octet&blocked != 0 {
		return "query blocked"
	}
	return ""
}
