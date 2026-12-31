package monitoredipchecks

import (
	"errors"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	ip, err := model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).FromRoute(r, "monitored_ip")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewMonitoredIP(&ip)); err != nil {
		return web.Fail(err)
	}
	limit := rate.PerMinute(1)
	key := "check-ip:" + strconv.FormatInt(ip.ID, 10)
	if _, err := rate.Attempt(r, key, limit); err != nil {
		var tooMany *rate.TooManyAttemptsError
		if errors.As(err, &tooMany) {
			inertia.Flash(r, "toast", "A check was already queued for this IP. Try again in a minute.")
			return web.RedirectRoute("monitored-ips.show", "monitored_ip", ip.ID)
		}
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.CheckBlocklists{MonitoredIPID: &ip.ID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Blocklist check queued.")
	return web.RedirectRoute("monitored-ips.show", "monitored_ip", ip.ID)
}
