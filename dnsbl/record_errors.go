package dnsbl

import (
	"context"
	"errors"
	"net"
	"regexp"
	"strings"

	"github.com/miekg/dns"
)

var internalHostPort = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}(?::\d+)?\b|\[[0-9a-fA-F:]+\](?::\d+)?|:[0-9]{2,5}\b`)

func plainDNSReason(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, errInvalidDNSName) {
		return "invalid name"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "DNS lookup timed out"
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "DNS lookup timed out"
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		if dnsErr.IsTimeout {
			return "DNS lookup timed out"
		}
		return "DNS lookup failed"
	}
	msg := err.Error()
	if strings.Contains(msg, "rcode "+dns.RcodeToString[dns.RcodeServerFailure]) {
		return "DNS server failed"
	}
	if strings.Contains(msg, "empty response") {
		return "DNS server returned no answer"
	}
	if strings.Contains(msg, "reply") && strings.Contains(msg, "mismatch") {
		return "DNS server returned an invalid answer"
	}
	if strings.Contains(msg, "truncated") {
		return "DNS server returned an incomplete answer"
	}
	if strings.Contains(msg, "no nameserver configured") {
		return "no DNS resolver configured"
	}
	reason := msg
	if internalHostPort.MatchString(reason) {
		return "DNS lookup failed"
	}
	return reason
}

func lookupMetaFrom(outcome Outcome, err error) lookupMeta {
	m := lookupMeta{Outcome: outcome, Err: err}
	if err != nil {
		m.ErrReason = plainDNSReason(err)
	}
	return m
}
