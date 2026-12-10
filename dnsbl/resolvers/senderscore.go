package resolvers

import (
	"net/netip"
	"strings"
)

func init() {
	Register(readSenderScore, "bl.score.senderscore.com")
}

// Flag bits used by the Sender Score block list. 127.255.255.255 is a blocked query,
// documented at https://knowledge.validity.com/hc/en-us/articles/20961730681243
// and mapped in https://github.com/rspamd/rspamd/blob/master/conf/modules.d/rbl.conf.
func readSenderScore(status, code string) (string, string) {
	addr, err := netip.ParseAddr(code)
	if err != nil || !addr.Is4() {
		return status, ""
	}
	ip := addr.As4()
	if ip[0] == 127 && ip[1] == 255 && ip[2] == 255 {
		return "error", "query blocked"
	}
	if ip[0] != 127 || ip[1] != 0 || ip[2] != 0 {
		return status, ""
	}
	return status, senderScoreNote(ip[3])
}

func senderScoreNote(octet byte) string {
	var names []string
	if octet&1 != 0 {
		names = append(names, "botnet")
	}
	if octet&2 != 0 {
		names = append(names, "no auth")
	}
	if octet&4 != 0 {
		names = append(names, "pristine")
	}
	if octet&8 != 0 {
		names = append(names, "suspect attachments")
	}
	if octet&16 != 0 {
		names = append(names, "sender score")
	}
	return strings.Join(names, ", ")
}
