package actions

import (
	"errors"
	"net"
	"net/mail"
	"strings"

	"golang.org/x/net/idna"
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
	if bracketed, isIP := bracketedIP(host); isIP {
		return "", errOrganizationalDomain
	} else if bracketed != "" {
		host = bracketed
	}
	if net.ParseIP(host) != nil {
		return "", errOrganizationalDomain
	}
	ascii, err := idna.Lookup.ToASCII(host)
	if err != nil {
		return "", errOrganizationalDomain
	}
	host = strings.Trim(strings.ToLower(ascii), ".")
	if host == "" {
		return "", errOrganizationalDomain
	}
	domain, err := publicsuffix.EffectiveTLDPlusOne(host)
	if err != nil {
		return "", err
	}
	return domain, nil
}

func bracketedIP(host string) (inner string, isIP bool) {
	if !strings.HasPrefix(host, "[") || !strings.HasSuffix(host, "]") {
		return "", false
	}
	inner = host[1 : len(host)-1]
	if net.ParseIP(inner) != nil {
		return "", true
	}
	return inner, false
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
