package middleware

import (
	"crypto/subtle"
	"net/http"

	"go.laravel.com/web"
)

type WebhookAuth struct{}

func (WebhookAuth) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Header.Get("webhook-id") != "" || r.Header.Get("webhook-timestamp") != "" || r.Header.Get("webhook-signature") != "" {
		return HMAC{}.Handle(r, next)
	}
	return BasicAuth{}.Handle(r, next)
}

func unauthorizedWebhook() *web.Response {
	return web.Abort(http.StatusUnauthorized).WithHeader("WWW-Authenticate", `Basic realm="inbound-parse"`)
}

func same(got, want string) bool {
	if want == "" || len(got) != len(want) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
