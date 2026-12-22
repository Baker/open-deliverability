package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/services"
)

type APIKey struct{}

func (APIKey) Handle(r *web.Request, next web.Next) *web.Response {
	if !same(r.BearerToken(), services.From(r).APIKey) {
		challenge := `Bearer realm="api"`
		if r.Header.Get("Authorization") != "" {
			challenge = `Bearer realm="api", error="invalid_token"`
		}
		return web.Abort(http.StatusUnauthorized).WithHeader("WWW-Authenticate", challenge)
	}
	return next(r)
}
