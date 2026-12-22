package ratelimit

import (
	"testing"

	"github.com/emmajiugo/laravel-go-openapi"
	"go.laravel.com/config"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/routes"
)

func TestPlansChangeOnlyTheSelectedRouteProfile(t *testing.T) {
	paid := &web.Request{}
	m := Middleware{PlanFor: func(r *web.Request) string {
		if r == paid {
			return "paid"
		}
		return "unknown"
	}}
	for _, tc := range []struct {
		caller *web.Request
		name   string
		want   int
	}{
		{paid, "version", 300},
		{paid, openapi.DocsRoute, 60},
		{paid, "webhooks.inbound-parse", 600},
		{&web.Request{}, "version", 60},
	} {
		got := m.resolve(tc.caller, tc.name)
		if got.Limit != rate.PerMinute(tc.want) || got.Bucket != tc.name {
			t.Errorf("%s: got %s in bucket %q, want %d/min in its own bucket", tc.name, got.Limit, got.Bucket, tc.want)
		}
	}
}

func TestEveryRouteHasItsOwnRateLimit(t *testing.T) {
	router := routing.New()
	cfg := &config.Config{}
	routes.Web(router, cfg)
	routes.API(router.Prefix("/api"), cfg)
	registered := map[string]bool{openapi.DocsRoute: true, openapi.SpecRoute: true}
	for _, route := range router.Routes() {
		if route.URI == "/{fallback...}" {
			continue
		}
		if route.Name == "" || registered[route.Name] {
			t.Errorf("%s needs a unique route name, got %q", route.URI, route.Name)
		}
		registered[route.Name] = true
	}
	for name := range registered {
		if catalog[name].Limit == (rate.Limit{}) {
			t.Errorf("%q has no rate-limit profile", name)
		}
		if bucket := (Middleware{}).resolve(nil, name).Bucket; bucket != name {
			t.Errorf("%q uses bucket %q", name, bucket)
		}
	}
	for name := range catalog {
		if !registered[name] {
			t.Errorf("no route registered for %q", name)
		}
	}
}
