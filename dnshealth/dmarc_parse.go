package dnshealth

import (
	"strings"

	"github.com/emersion/go-msgauth/dmarc"

	"app/models"
)

// ParseDMARCRecord parses a DMARC TXT value with go-msgauth/dmarc, matching the
// invalid-error shapes used for seed-message DMARC checks.
func ParseDMARCRecord(txt string) (*dmarc.Record, string) {
	rec, err := dmarc.Parse(txt)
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
