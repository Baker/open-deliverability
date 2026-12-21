package monitorimports

import (
	"net/http"
	"strconv"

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
	imports, err := model.Query[models.MonitorImport]().
		WhereEq("team_id", teamID).
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	if imports.CurrentPage() > imports.LastPage() {
		if imports.LastPage() == 1 {
			return web.Redirect("/imports")
		}
		return web.Redirect("/imports?page=" + strconv.Itoa(imports.LastPage()))
	}
	return inertia.Render("Monitors/ImportHistory", inertia.Props{
		"imports": imports.WithQueryString(),
	})
}
