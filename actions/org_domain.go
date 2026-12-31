package actions

import (
	"errors"
	"net"
	"net/mail"
	"strings"

	"golang.org/x/net/publicsuffix"
)

var errOrganizationalDomain = errors.New("organizational domain unavailable")

// OrganizationalDomain returns the registrable domain for host using the public suffix list.
// host may be a hostname or an email-style value; only the domain part is used when an @ is present.
// Input is normalized (trimmed, lowercased, trailing dot removed). IP addresses and other hosts
// without a registrable domain return an error.
func OrganizationalDomain(host string) (string, error) {
	host = strings.TrimSpace(host)
	if parsed, err := mail.ParseAddress(host); err == nil {
		host = parsed.Address
	}
	host = normalizeDomainHost(host)
	if host == "" {
		return "", errOrganizationalDomain
	}
	if net.ParseIP(host) != nil {
		return "", errOrganizationalDomain
	}
	domain, err := publicsuffix.EffectiveTLDPlusOne(host)
	if err != nil {
		return "", err
	}
	return domain, nil
}

func normalizeDomainHost(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if at := strings.LastIndex(value, "@"); at >= 0 {
		value = value[at+1:]
	}
	value = strings.Trim(strings.ToLower(value), ".")
	return value
}
