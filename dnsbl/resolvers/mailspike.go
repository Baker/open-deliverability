package resolvers

import "net/netip"

func init() {
	Register(readMailspikeBlock, "bl.mailspike.net")
	Register(readMailspikeWave, "z.mailspike.net")
	Register(readMailspikeRep, "rep.mailspike.net")
}

// Levels from https://mailspike.io/ip_verify/usage.
// bl.mailspike.net blocks a spam wave (127.0.0.2) and reputation L5–L3.
// rep.mailspike.net publishes every level. L2 and better are not a block.
func readMailspikeBlock(status, code string) (string, string) {
	return mailspike(status, code, true)
}

func readMailspikeWave(status, code string) (string, string) {
	octet, ok := mailspikeOctet(code)
	if !ok {
		return status, ""
	}
	if octet == 2 {
		return status, "spam wave"
	}
	return status, ""
}

func readMailspikeRep(status, code string) (string, string) {
	return mailspike(status, code, false)
}

func mailspike(status, code string, blockList bool) (string, string) {
	octet, ok := mailspikeOctet(code)
	if !ok {
		return status, ""
	}
	if blockList && octet == 2 {
		return status, "spam wave"
	}
	note, block := mailspikeLevel(octet)
	if note == "" {
		return status, ""
	}
	if !block {
		status = "clean"
	}
	return status, note
}

func mailspikeLevel(octet byte) (string, bool) {
	switch octet {
	case 10:
		return "L5", true
	case 11:
		return "L4", true
	case 12:
		return "L3", true
	case 13:
		return "L2", false
	case 14:
		return "L1", false
	case 15:
		return "neutral", false
	case 16:
		return "H1", false
	case 17:
		return "H2", false
	case 18:
		return "H3", false
	case 19:
		return "H4", false
	case 20:
		return "H5", false
	default:
		return "", false
	}
}

func mailspikeOctet(code string) (byte, bool) {
	addr, err := netip.ParseAddr(code)
	if err != nil || !addr.Is4() {
		return 0, false
	}
	ip := addr.As4()
	if ip[0] != 127 || ip[1] != 0 || ip[2] != 0 {
		return 0, false
	}
	return ip[3], true
}
