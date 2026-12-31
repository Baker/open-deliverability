package resolvers

import "testing"

func TestSpamhausDBLDecodesListingAndBlockedCodes(t *testing.T) {
	cases := []struct {
		code   string
		status string
		note   string
	}{
		{"127.0.1.2", "listed", "spam domain"},
		{"127.0.1.4", "listed", "phishing domain"},
		{"127.0.1.5", "listed", "malware domain"},
		{"127.0.1.6", "listed", "botnet command-and-control domain"},
		{"127.0.1.102", "listed", "abused legitimate spam domain"},
		{"127.0.1.103", "listed", "abused legitimate phishing domain"},
		{"127.0.1.104", "listed", "abused legitimate malware domain"},
		{"127.0.1.105", "listed", "abused legitimate botnet command-and-control domain"},
		{"127.0.1.255", "error", "query blocked"},
		{"127.0.0.1", "error", "query blocked"},
		{"127.0.1.99", "listed", ""},
	}
	for _, tc := range cases {
		status, note := Apply("dbl.spamhaus.org", "listed", tc.code)
		if status != tc.status || note != tc.note {
			t.Fatalf("%s = %q %q want %q %q", tc.code, status, note, tc.status, tc.note)
		}
	}
}
