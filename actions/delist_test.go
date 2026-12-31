package actions

import "testing"

func TestDelistHrefEncodesTarget(t *testing.T) {
	got := DelistHref("https://check.spamhaus.org/listed/?searchterm={target}", "203.0.113.10")
	want := "https://check.spamhaus.org/listed/?searchterm=203.0.113.10"
	if got != want {
		t.Fatalf("DelistHref = %q, want %q", got, want)
	}
}
