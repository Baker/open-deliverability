package monitoreddomainimportlines

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	teamID, ok := models.CurrentUser(r).TeamID()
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
	if imp.Status != actions.ImportDraft {
		return web.Abort(http.StatusNotFound)
	}
	line, err := r.PathInt("line")
	if err != nil || line < 1 {
		return web.Abort(http.StatusNotFound)
	}
	if err := actions.RemoveMonitorImportLine(r, &imp, int(line)); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/monitored-domains/imports/" + r.PathValue("monitor_import"))
}
