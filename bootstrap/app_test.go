package bootstrap

import "testing"

func TestTooManyRequestsMessageExplainsTheLimitAndWait(t *testing.T) {
	cases := []struct {
		limit, retry, want string
	}{
		{"60", "1", "This client has reached its limit of 60 requests. Retry after 1 second."},
		{"60", "12", "This client has reached its limit of 60 requests. Retry after 12 seconds."},
		{"", "1", "Too many requests. Retry after 1 second."},
		{"", "12", "Too many requests. Retry after 12 seconds."},
		{"", "", "Too many requests."},
	}
	for _, tc := range cases {
		if got := tooManyRequestsMessage(tc.limit, tc.retry); got != tc.want {
			t.Errorf("tooManyRequestsMessage(%q, %q) = %q, want %q", tc.limit, tc.retry, got, tc.want)
		}
	}
}
