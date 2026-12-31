package dnsbl

import "testing"

func TestLookupErrorCategory(t *testing.T) {
	timeout := LookupErrorCategory("multi.uribl.com", Result{Status: Error, Error: "timed out"})
	if timeout != "timeout" {
		t.Fatalf("timeout = %q", timeout)
	}
	refused := LookupErrorCategory("multi.uribl.com", Result{Status: Error, ReturnCode: "127.0.0.1"})
	if refused != "refused_or_blocked" {
		t.Fatalf("refused = %q", refused)
	}
	lookup := LookupErrorCategory("dbl.spamhaus.org", Result{Status: Error, Error: "lookup failed"})
	if lookup != "lookup_failed" {
		t.Fatalf("lookup = %q", lookup)
	}
	if LookupErrorCategory("dbl.spamhaus.org", Result{Status: Listed}) != "" {
		t.Fatal("clean result should not set category")
	}
}
