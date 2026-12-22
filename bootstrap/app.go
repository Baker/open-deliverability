package bootstrap

import (
	"net/http"

	"github.com/emmajiugo/laravel-go-openapi"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/middleware"
	"app/models"
	"app/ratelimit"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{openapi.New(routes.OpenAPI)},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global.Prepend(middleware.DocsCopy{})
			if cfg.App.Env == config.Local {
				m.Global.Prepend(middleware.ViteDev{})
			}
			m.Global.Append(ratelimit.Middleware{})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
			m.Web.Append(ratelimit.Middleware{})
			m.API.Append(ratelimit.Middleware{})
		},
		Views: resources.Views,
		Errors: web.Errors{
			DontFlash: []string{"query_zone"},
			Respond:   finishError,
		},

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,
		Morphs:     []any{models.MonitoredIP{}, models.MonitoredDomain{}},

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	var account any
	if user := models.CurrentUser(r); user != nil {
		account = map[string]any{
			"id":       user.ID,
			"name":     user.Name,
			"email":    user.Email,
			"is_admin": user.IsAdmin,
		}
	}

	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth":   map[string]any{"user": account},
	}, nil
}

func finishError(r *web.Request, res *web.Response, _ error) *web.Response {
	if res.Status != http.StatusTooManyRequests {
		return res
	}

	res = res.WithHeader("Cache-Control", "no-store")
	if r.ExpectsJSON() {
		return res.WithBody(web.JSON(map[string]string{
			"message": tooManyRequestsMessage(res.Header.Get("X-RateLimit-Limit"), res.Header.Get("Retry-After")),
		}))
	}

	return res
}

func tooManyRequestsMessage(limit, retry string) string {
	switch {
	case limit != "" && retry == "1":
		return "This client has reached its limit of " + limit + " requests. Retry after 1 second."
	case limit != "" && retry != "":
		return "This client has reached its limit of " + limit + " requests. Retry after " + retry + " seconds."
	case retry == "1":
		return "Too many requests. Retry after 1 second."
	case retry != "":
		return "Too many requests. Retry after " + retry + " seconds."
	default:
		return "Too many requests."
	}
}
