package models

import "testing"

func TestDisplayMonitorAddressPassthroughAndUnmap(t *testing.T) {
	if got := DisplayMonitorAddress("not-an-ip"); got != "not-an-ip" {
		t.Fatalf("got = %q", got)
	}
	if got := DisplayMonitorAddress("::ffff:203.0.113.10"); got != "203.0.113.10" {
		t.Fatalf("got = %q", got)
	}
}
