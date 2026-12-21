package monitoreddomainimportdismissals

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	teamID, ok := user.TeamID()
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	imp, err := model.Query[models.MonitorImport]().
		WhereEq("team_id", teamID).
		WhereEq("kind", actions.ImportKindDomain).
		FromRoute(r, "monitor_import")
	if err != nil {
		return web.Fail(err)
	}
	latest, err := actions.LatestMonitorImport(r, teamID, actions.ImportKindDomain)
	if err != nil {
		return web.Fail(err)
	}
	if latest == nil || latest.ID != imp.ID {
		return web.Abort(http.StatusNotFound)
	}
	if err := actions.DismissMonitorImportBanner(r, user, imp); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("monitored-domains.index")
}
