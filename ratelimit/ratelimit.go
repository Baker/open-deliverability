package ratelimit

import (
	"github.com/emmajiugo/laravel-go-openapi"
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

var (
	extraSmall = middleware.ThrottlePerMinute(5)
	small      = middleware.ThrottlePerMinute(10)
	medium     = middleware.ThrottlePerMinute(30)
	high       = middleware.ThrottlePerMinute(60)
	extraHigh  = middleware.ThrottlePerMinute(120)
	ultra      = middleware.ThrottlePerMinute(300)
	maximum    = middleware.ThrottlePerMinute(600)
)

var catalog = map[string]middleware.Throttle{
	"version":                high,
	"webhooks.inbound-parse": maximum,
	openapi.DocsRoute:        high,
	openapi.SpecRoute:        high,

	"home":           high,
	"login":          high,
	"login.store":    small,
	"register":       high,
	"register.store": extraSmall,
	"logout":         high,
	"dashboard":      extraHigh,

	"groups.index":          extraHigh,
	"groups.store":          high,
	"groups.show":           extraHigh,
	"groups.update":         high,
	"groups.destroy":        high,
	"group-ips.store":       high,
	"group-ips.destroy":     high,
	"group-domains.store":   high,
	"group-domains.destroy": high,
	"imports.index":         extraHigh,

	"monitored-ips.index":                 extraHigh,
	"monitored-ips.store":                 high,
	"monitored-ips.import":                extraHigh,
	"monitored-ips.import.store":          small,
	"monitored-ips.imports.show":          extraHigh,
	"monitored-ips.imports.update":        small,
	"monitored-ips.imports.lines.update":  high,
	"monitored-ips.imports.lines.destroy": high,
	"monitored-ips.imports.dismissal":     high,
	"monitored-ips.show":                  extraHigh,
	"monitored-ips.update":                high,
	"monitored-ips.destroy":               high,
	"monitored-ip-checks.store":           small,

	"monitored-domains.index":                 extraHigh,
	"monitored-domains.store":                 high,
	"monitored-domains.import":                extraHigh,
	"monitored-domains.import.store":          small,
	"monitored-domains.imports.show":          extraHigh,
	"monitored-domains.imports.update":        small,
	"monitored-domains.imports.lines.update":  high,
	"monitored-domains.imports.lines.destroy": high,
	"monitored-domains.imports.dismissal":     high,
	"monitored-domains.show":                  extraHigh,
	"monitored-domains.update":                high,
	"monitored-domains.destroy":               high,
	"monitored-domain-checks.store":           small,

	"seed-list.show":               extraHigh,
	"seed-list.csv":                small,
	"seed-addresses.rotate":        small,
	"seed-address-rotations.store": small,
	"seed-tests.index":             extraHigh,
	"seed-tests.show":              extraHigh,

	"blocklists.index":       extraHigh,
	"blocklists.store":       medium,
	"blocklists.edit":        medium,
	"blocklists.update":      medium,
	"blocklists.destroy":     medium,
	"seed-inboxes.index":     extraHigh,
	"seed-inboxes.store":     medium,
	"seed-inboxes.destroy":   medium,
	"seed-inbox-tests.store": medium,
}

var planOverrides = map[string]map[string]middleware.Throttle{
	"paid": {"version": ultra},
}

type Middleware struct {
	PlanFor func(*web.Request) string
}

func (m Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	name := r.Route().Name
	if name == "" {
		// OpenAPI registers bare routes outside the web and API groups.
		switch r.URL.Path {
		case "/api/docs":
			name = openapi.DocsRoute
		case "/api/docs/openapi.json":
			name = openapi.SpecRoute
		default:
			return next(r)
		}
	}
	return m.resolve(r, name).Handle(r, next)
}

func (m Middleware) resolve(r *web.Request, name string) middleware.Throttle {
	profile, ok := catalog[name]
	if !ok {
		profile = high
	}
	if m.PlanFor != nil {
		if override, ok := planOverrides[m.PlanFor(r)][name]; ok {
			profile = override
		}
	}
	return profile.WithBucket(name)
}
