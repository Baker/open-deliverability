package middleware

import (
	"crypto/subtle"
	"net/http"

	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Admin struct{}

func (Admin) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsAdmin {
		return web.Abort(http.StatusForbidden)
	}
	return next(r)
}

type WebhookAuth struct{}

func (WebhookAuth) Handle(r *web.Request, next web.Next) *web.Response {
	user, password, ok := r.BasicAuth()
	cfg := services.From(r)
	if !ok || !same(user, cfg.WebhookUser) || !same(password, cfg.WebhookPassword) {
		return web.Abort(http.StatusUnauthorized).WithHeader("WWW-Authenticate", `Basic realm="inbound-parse"`)
	}
	return next(r)
}

func same(got, want string) bool {
	if want == "" || len(got) != len(want) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
