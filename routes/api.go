package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/inboundparse"
	appmiddleware "app/middleware"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version).Middleware(appmiddleware.APIKey{}).Name("version")
	route.Post("/webhooks/inbound-parse", inboundparse.Store).
		Middleware(appmiddleware.WebhookAuth{}).
		Name("webhooks.inbound-parse")
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
