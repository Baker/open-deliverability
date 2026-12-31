package monitoreddomainchecks

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	teamID, ok := models.CurrentUser(r).TeamID()
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	domain, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).FromRoute(r, "monitored_domain")
	if err != nil {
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
	if _, err := queue.Dispatch(r, jobs.CheckDNSHealth{MonitoredDomainID: &domain.ID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Checks queued.")
	return web.RedirectRoute("monitored-domains.show", "monitored_domain", domain.ID)
}
