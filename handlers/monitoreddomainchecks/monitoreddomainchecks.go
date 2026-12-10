package monitoreddomainchecks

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
	domain, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).FromRoute(r, "monitored_domain")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.CheckBlocklists{MonitoredDomainID: &domain.ID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Blocklist check queued.")
	return web.RedirectRoute("monitored-domains.show", "monitored_domain", domain.ID)
}
