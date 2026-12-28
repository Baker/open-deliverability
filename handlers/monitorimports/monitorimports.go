package monitorimports

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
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
