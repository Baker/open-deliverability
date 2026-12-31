package dnshealth_test

import (
	"context"
	"testing"

	"app/dnshealth"
)

func TestCheckReverseDNSInvalidAddress(t *testing.T) {
	got := dnshealth.CheckReverseDNS(context.Background(), nil, "not-an-ip")
	if got.Status != "error" || got.Error != "invalid IP address" {
		t.Fatalf("result = %+v", got)
	}
}
