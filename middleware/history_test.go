package middleware

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/web"
)

func TestHistoryEncryptionAvailableFollowsTheBrowserSecureContext(t *testing.T) {
	cases := []struct {
		host string
		tls  bool
		want bool
	}{
		{host: "localhost:8000", want: true},
		{host: "127.0.0.1:8000", want: true},
		{host: "[::1]:8000", want: true},
		{host: "localhost", want: true},
		{host: "192.168.1.108:8000", want: false},
		{host: "example.com", want: false},
		{host: "192.168.1.108:8000", tls: true, want: true},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
		req.Host = tc.host
		if tc.tls {
			req.TLS = &tls.ConnectionState{}
		}
		got := HistoryEncryptionAvailable(&web.Request{Request: req})
		if got != tc.want {
			t.Errorf("host %s tls %v: got %v, want %v", tc.host, tc.tls, got, tc.want)
		}
	}
}
