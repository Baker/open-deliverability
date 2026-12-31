package dnsbl

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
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
		{&net.DNSError{Err: "refused", Server: "10.0.0.53:53", IsTimeout: false}, "DNS lookup failed", "10.0.0.53"},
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
