package middleware

import (
	"go.laravel.com/web"

	"app/services"
)

type BasicAuth struct{}

func (BasicAuth) Handle(r *web.Request, next web.Next) *web.Response {
	user, password, ok := r.BasicAuth()
	cfg := services.From(r)
	if !ok || !same(user, cfg.WebhookUser) || !same(password, cfg.WebhookPassword) {
		return unauthorizedWebhook()
	}
	return next(r)
}
