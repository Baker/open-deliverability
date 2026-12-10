package resolvers

import (
	"net/netip"
	"strings"
)

const (
	surblBlocked = 1
	surblDM      = 4
	surblPH      = 8
	surblMW      = 16
	surblCT      = 32
	surblAbuse   = 64
	surblCR      = 128
)

func init() {
	Register(readSURBL, "multi.surbl.org")
}

// Bitmask, including the blocked 127.0.0.1 code, from https://www.surbl.org/lists.
func readSURBL(status, code string) (string, string) {
	note := surblMeaning(code)
	if note == "query blocked" {
		status = "error"
	}
	return status, note
}

func surblMeaning(code string) string {
	addr, err := netip.ParseAddr(code)
	if err != nil || !addr.Is4() {
		return ""
	}
	ip := addr.As4()
	if ip[0] != 127 || (ip[1] == 255 && ip[2] == 255) {
		return ""
	}
	octet := ip[3]
	var names []string
	if octet&surblDM != 0 {
		names = append(names, "DM")
	}
	if octet&surblPH != 0 {
		names = append(names, "PH")
	}
	if octet&surblMW != 0 {
		names = append(names, "MW")
	}
	if octet&surblCT != 0 {
		names = append(names, "CT")
	}
	if octet&surblAbuse != 0 {
		names = append(names, "ABUSE")
	}
	if octet&surblCR != 0 {
		names = append(names, "CR")
	}
	if len(names) > 0 {
		return strings.Join(names, ", ")
	}
	if octet&surblBlocked != 0 {
		return "query blocked"
	}
	return ""
}
