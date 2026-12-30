package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"

	"go.laravel.com/rate"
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
	limit := rate.PerMinute(20)
	key := "webhook:" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		var tooMany *rate.TooManyAttemptsError
		if errors.As(err, &tooMany) {
			return web.Abort(http.StatusTooManyRequests)
		}
		return web.Abort(http.StatusInternalServerError)
	}

	user, password, ok := r.BasicAuth()
	cfg := services.From(r)
	if !ok || !same(user, cfg.WebhookUser) || !same(password, cfg.WebhookPassword) {
		_ = rate.Hit(r, key, limit)
		return web.Abort(http.StatusUnauthorized).WithHeader("WWW-Authenticate", `Basic realm="inbound-parse"`)
	}
	return next(r)
}

func same(got, want string) bool {
	if want == "" {
		return false
	}
	gotSum := sha256.Sum256([]byte(got))
	wantSum := sha256.Sum256([]byte(want))
	return subtle.ConstantTimeCompare(gotSum[:], wantSum[:]) == 1
}
