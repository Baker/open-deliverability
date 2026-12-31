package dnshealth

import (
	"strconv"
	"strings"

	"app/models"
)

func dmarcDecodeTXTEscapes(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		if i+3 < len(s) && isDecDigit(s[i+1]) && isDecDigit(s[i+2]) && isDecDigit(s[i+3]) {
			n, _ := strconv.Atoi(s[i+1 : i+4])
			if n <= 255 {
				b.WriteByte(byte(n))
				i += 3
				continue
			}
		}
		switch s[i+1] {
		case '\\', '"':
			b.WriteByte(s[i+1])
			i++
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func isDecDigit(b byte) bool { return b >= '0' && b <= '9' }

func dmarcKnownTag(name string) bool {
	switch name {
	case "v", "p", "sp", "pct", "rua", "ruf", "fo", "rf", "ri", "adkim", "aspf":
		return true
	default:
		return false
	}
}

// dmarcRecordHasValidVersion reports whether raw TXT is a DMARC candidate per
// RFC 7489 §6.6.3: the first tag must be v=DMARC1 (value case-sensitive). Leading
// whitespace on the record and around '=' is allowed; the tag name v is matched
// case-insensitively. A leading ";" (empty first tag) or any other first tag
// discards the record.
func dmarcRecordHasValidVersion(raw string) bool {
	decoded := dmarcDecodeTXTEscapes(strings.TrimSpace(raw))
	parts := strings.Split(decoded, ";")
	if len(parts) == 0 {
		return false
	}
	first := strings.TrimSpace(parts[0])
	if first == "" {
		return false
	}
	name, val, ok := strings.Cut(first, "=")
	if !ok {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(name), "v") {
		return false
	}
	return strings.TrimSpace(val) == "DMARC1"
}

func dmarcDuplicateTagReason(s string) string {
	seen := map[string]bool{}
	for _, part := range strings.Split(s, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, _, found := strings.Cut(part, "=")
		if !found {
			continue
		}
		name = strings.TrimSpace(strings.ToLower(name))
		if name == "" {
			continue
		}
		if seen[name] {
			if name == "p" {
				return models.DMARCInvalidReasonDuplicateP
			}
			if dmarcKnownTag(name) {
				return models.DMARCInvalidReasonDuplicateTag
			}
			continue
		}
		seen[name] = true
	}
	return ""
}

func dmarcNormalizeForParse(s string) string {
	var parts []string
	for _, part := range strings.Split(s, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, val, found := strings.Cut(part, "=")
		if !found {
			parts = append(parts, strings.ToLower(part))
			continue
		}
		name = strings.TrimSpace(strings.ToLower(name))
		val = strings.TrimSpace(val)
		val = strings.TrimSpace(dmarcNormalizeTagValue(name, val))
		parts = append(parts, name+"="+val)
	}
	return strings.Join(parts, "; ")
}

func dmarcNormalizeTagValue(name, val string) string {
	switch name {
	case "v":
		val = strings.TrimSpace(val)
		if val == "DMARC1" {
			return "DMARC1"
		}
		return val
	case "p", "sp":
		return strings.ToLower(val)
	case "adkim", "aspf":
		return strings.ToLower(val)
	case "fo":
		return strings.ToLower(val)
	case "rf":
		pieces := strings.Split(val, ":")
		for i := range pieces {
			pieces[i] = strings.ToLower(strings.TrimSpace(pieces[i]))
		}
		return strings.Join(pieces, ":")
	default:
		return val
	}
}

func dmarcInjectImplicitP(decoded string) string {
	if dmarcTagPresent(decoded, "p") {
		return decoded
	}
	if !dmarcTagPresent(decoded, "rua") && !dmarcTagPresent(decoded, "ruf") {
		return decoded
	}
	decoded = strings.TrimSpace(decoded)
	if decoded == "" {
		return decoded
	}
	if !strings.HasSuffix(decoded, ";") {
		decoded += ";"
	}
	return decoded + " p=none"
}

func dmarcPrepareRecordForParse(raw string) (string, string) {
	decoded := dmarcDecodeTXTEscapes(raw)
	if reason := dmarcDuplicateTagReason(decoded); reason != "" {
		return "", reason
	}
	withP := dmarcInjectImplicitP(decoded)
	return dmarcNormalizeForParse(withP), ""
}
