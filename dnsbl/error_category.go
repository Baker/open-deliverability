package dnsbl

import (
	"strings"

	"app/dnsbl/resolvers"
)

// LookupErrorCategory maps a failed DNSBL lookup to a privacy-safe label for storage.
// It never includes resolver text, query zones, or keys.
func LookupErrorCategory(zone string, result Result) string {
	if result.Status != Error {
		return ""
	}
	switch result.Error {
	case "timed out":
		return "timeout"
	case "":
		if note := resolvers.Note(zone, result.ReturnCode); note == "query blocked" {
			return "refused_or_blocked"
		}
		if result.ReturnCode != "" {
			return "refused_or_blocked"
		}
		return "lookup_failed"
	case "lookup failed":
		return "lookup_failed"
	default:
		return "lookup_failed"
	}
}

// ListedNote is the short catalog label for a listing return code.
func ListedNote(zone, returnCode string) string {
	return strings.TrimSpace(resolvers.Note(zone, returnCode))
}
