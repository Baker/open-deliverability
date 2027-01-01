package middleware

import (
	"net"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// HistoryEncryption turns history encryption off when the browser cannot use
// Web Crypto. Plain HTTP on a LAN address is not a secure context, and Inertia
// visits fail there if the page still asks for encryption.
type HistoryEncryption struct{}

func (HistoryEncryption) Handle(r *web.Request, next web.Next) *web.Response {
	if !HistoryEncryptionAvailable(r) {
		inertia.EncryptHistory(r, false)
	}
	return next(r)
}

func HistoryEncryptionAvailable(r *web.Request) bool {
	if r.TLS != nil {
		return true
	}
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
