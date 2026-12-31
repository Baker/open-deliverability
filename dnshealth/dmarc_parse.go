package dnshealth

import (
	"strings"

	"github.com/emersion/go-msgauth/dmarc"

	"app/models"
)

// ParseDMARCRecord parses a DMARC TXT value with go-msgauth/dmarc, matching the
// invalid-error shapes used for seed-message DMARC checks. Tag names and
// enumerated values are normalized per RFC 7489 before parsing.
func ParseDMARCRecord(txt string) (*dmarc.Record, string) {
	normalized, reason := dmarcPrepareRecordForParse(txt)
	if reason != "" {
		return nil, reason
	}
	rec, err := dmarc.Parse(normalized)
	if err == nil {
		return rec, ""
	}
	return nil, dmarcInvalidReason(err)
}

func dmarcInvalidReason(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "missing a 'p' parameter"):
		return models.DMARCInvalidReasonMissingP
	case strings.Contains(msg, "malformed params"):
		return models.DMARCInvalidReasonMalformed
	case strings.Contains(msg, "invalid policy"):
		return models.DMARCInvalidReasonBadPolicy
	case strings.Contains(msg, "invalid parameter 'pct'"):
		return models.DMARCInvalidReasonBadPct
	case strings.Contains(msg, "invalid alignment mode"):
		return models.DMARCInvalidReasonBadAlignment
	case strings.Contains(msg, "invalid failure option"):
		return models.DMARCInvalidReasonBadFailureOpt
	case strings.Contains(msg, "invalid parameter 'rf'"):
		return models.DMARCInvalidReasonBadReportFormat
	case strings.Contains(msg, "invalid parameter 'ri'"):
		return models.DMARCInvalidReasonBadInterval
	default:
		return models.DMARCInvalidReasonSyntax
	}
}
