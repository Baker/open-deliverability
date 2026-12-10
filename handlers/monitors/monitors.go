package monitors

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	teamID, ok := models.CurrentUser(r).TeamID()
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	ips, err := model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).OrderBy("address").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	domains, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).OrderBy("domain").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Monitors/Index", inertia.Props{
		"ips":     ips,
		"domains": domains,
	})
}
