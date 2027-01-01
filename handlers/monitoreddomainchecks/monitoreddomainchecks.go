package monitoreddomainchecks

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
	domain, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).FromRoute(r, "monitored_domain")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewMonitoredDomain(&domain)); err != nil {
		return web.Fail(err)
	}
	limit := rate.PerMinute(1)
	key := "check-domain:" + strconv.FormatInt(domain.ID, 10)
	if _, err := rate.Attempt(r, key, limit); err != nil {
		var tooMany *rate.TooManyAttemptsError
		if errors.As(err, &tooMany) {
			inertia.Flash(r, "toast", "A check was already queued for this domain. Try again in a minute.")
			return web.RedirectRoute("monitored-domains.show", "monitored_domain", domain.ID)
		}
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Blocklist check queued.")
	return web.RedirectRoute("monitored-domains.show", "monitored_domain", domain.ID)
}
