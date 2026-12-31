package dnsbl

import (
	"context"
	"errors"
	"net"
	"strings"

	"github.com/miekg/dns"
)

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
		return "DNS lookup failed."
	}
	msg := err.Error()
	if strings.Contains(msg, "rcode "+dns.RcodeToString[dns.RcodeServerFailure]) {
		return "DNS server failed"
	}
	return "DNS lookup failed."
}

// ClientDNSReason maps resolver failures to copy safe for clients and persisted JSON.
func ClientDNSReason(err error) string {
	return ClientDNSReasonString(plainDNSReason(err))
}

// ClientDNSReasonString allowlists only plain timeout and server-failure messages.
func ClientDNSReasonString(plain string) string {
	switch plain {
	case "DNS lookup timed out", "DNS server failed":
		return plain
	case "":
		return ""
	default:
		return "DNS lookup failed"
	}
}

func lookupMetaFrom(outcome Outcome, err error) lookupMeta {
	m := lookupMeta{Outcome: outcome, Err: err}
	if err != nil {
		m.ErrReason = plainDNSReason(err)
	}
	return m
}
