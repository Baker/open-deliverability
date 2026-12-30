package middleware

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"net/http"
	"sync"

	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// compareKey keys the webhook credential MAC. A process-local key is enough:
// the MAC is compared immediately and never stored.
var compareKey = sync.OnceValue(func() []byte {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	return key
})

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
	return hmac.Equal(credentialMAC(got), credentialMAC(want))
}

func credentialMAC(value string) []byte {
	mac := hmac.New(sha256.New, compareKey())
	mac.Write([]byte(value))
	return mac.Sum(nil)
}
