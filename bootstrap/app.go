package bootstrap

import (
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/middleware"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			url := env.String("DATABASE_URL", "")
			if strings.HasPrefix(url, "sqlite:") {
				cfg.Database.Connection.Init = append(cfg.Database.Connection.Init, "PRAGMA secure_delete = ON")
			}
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if cfg.App.Env == config.Local {
				m.Global.Prepend(middleware.ViteDev{})
			}

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
			m.Web.Append(middleware.HistoryEncryption{})
		},
		Views: resources.Views,
		Errors: web.Errors{
			DontFlash: []string{"query_zone", "password", "password_confirmation", "current_password", "code"},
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
	var team any
	teams := []map[string]any{}
	if user := models.CurrentUser(r); user != nil {
		if err := actions.EnsureCurrentTeam(r, user); err != nil {
			return nil, err
		}
		account = map[string]any{
			"id":           user.ID,
			"name":         user.Name,
			"first_name":   user.FirstName,
			"last_name":    user.LastName,
			"display_name": user.DisplayName(),
			"email":        user.Email,
			"is_admin":     user.IsAdmin,
		}
		memberships, err := model.Query[models.TeamMembership]().WhereEq("user_id", user.ID).OrderBy("id").Get(r)
		if err != nil {
			return nil, err
		}
		ids := make([]int64, 0, len(memberships))
		roles := map[int64]string{}
		for _, membership := range memberships {
			ids = append(ids, membership.TeamID)
			roles[membership.TeamID] = membership.Role
		}
		if len(ids) > 0 {
			rows, err := model.Query[models.Team]().WhereIn("id", ids).OrderBy("name").OrderBy("id").Get(r)
			if err != nil {
				return nil, err
			}
			for _, row := range rows {
				item := map[string]any{"id": row.ID, "name": row.Name, "role": roles[row.ID]}
				teams = append(teams, item)
				if active, ok := user.ActiveTeamID(r); ok && row.ID == active {
					team = item
				}
			}
		}
	}

	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth":   map[string]any{"user": account, "team": team, "teams": teams},
	}, nil
}
