package monitoredipchecks

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	teamID, ok := models.CurrentUser(r).TeamID()
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	ip, err := model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).FromRoute(r, "monitored_ip")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.CheckBlocklists{MonitoredIPID: &ip.ID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Blocklist check queued.")
	return web.RedirectRoute("monitored-ips.show", "monitored_ip", ip.ID)
}
