package dnsbl

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"

	"github.com/miekg/dns"
)

func TestPlainDNSReason(t *testing.T) {
	tests := []struct {
		err    error
		plain  string
		noLeak string
	}{
		{context.DeadlineExceeded, "DNS lookup timed out", ""},
		{errInvalidDNSName, "invalid name", ""},
		{errors.New("dns: rcode SERVFAIL"), "DNS server failed", ""},
		{&net.DNSError{Err: "refused", Server: "10.0.0.53:53", IsTimeout: false}, "DNS lookup failed.", "10.0.0.53"},
		{errors.New("network is unreachable"), "DNS lookup failed.", ""},
		{errors.New("context canceled"), "DNS lookup failed.", ""},
		{errors.New("dns: bad rdata"), "DNS lookup failed.", ""},
		{errors.New("dns: rcode REFUSED"), "DNS lookup failed.", ""},
		{errors.New("connection refused"), "DNS lookup failed.", ""},
	}
	for _, tt := range tests {
		got := plainDNSReason(tt.err)
		if got != tt.plain {
			t.Fatalf("plainDNSReason(%v) = %q want %q", tt.err, got, tt.plain)
		}
		if tt.noLeak != "" && strings.Contains(got, tt.noLeak) {
			t.Fatalf("leaked %q in %q", tt.noLeak, got)
		}
	}
}

func TestClientDNSReasonMapsRefusedRcode(t *testing.T) {
	err := errors.New("dns: rcode " + dns.RcodeToString[dns.RcodeRefused])
	if got := ClientDNSReason(err); got != "DNS lookup failed" {
		t.Fatalf("ClientDNSReason = %q", got)
	}
}
