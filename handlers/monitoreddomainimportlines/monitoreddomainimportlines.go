package monitoreddomainimportlines

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateImportLine struct {
	Label     string `json:"label" transform:"lowercase"`
	GroupID   *int64 `json:"group_id"`
	GroupName string `json:"group_name" transform:"lowercase"`
}

func (f *UpdateImportLine) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Max(255)),
		rule.Field(&f.GroupName, rule.Max(255)),
	)
}

func Update(r *web.Request) *web.Response {
	imp, failed := findDraftImport(r)
	if failed != nil {
		return failed
	}
	line, err := r.PathInt("line")
	if err != nil || line < 1 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[UpdateImportLine]()
	if err != nil {
		return web.Fail(err)
	}
	groupID, failed := resolveGroup(r, imp.TeamID, form.GroupID, form.GroupName)
	if failed != nil {
		return failed
	}
	if err := actions.UpdateMonitorImportLine(r, &imp, int(line), strings.ToLower(strings.TrimSpace(form.Label)), groupID); err != nil {
		if errors.Is(err, actions.ErrImportLineMissing) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.Redirect("/monitored-domains/imports/" + r.PathValue("monitor_import"))
}

func Destroy(r *web.Request) *web.Response {
	imp, failed := findDraftImport(r)
	if failed != nil {
		return failed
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

func findDraftImport(r *web.Request) (models.MonitorImport, *web.Response) {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return models.MonitorImport{}, web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	imp, err := model.Query[models.MonitorImport]().
		WhereEq("team_id", teamID).
		WhereEq("kind", actions.ImportKindDomain).
		FromRoute(r, "monitor_import")
	if err != nil {
		return models.MonitorImport{}, web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateMonitorImport(&imp)); err != nil {
		return models.MonitorImport{}, web.Fail(err)
	}
	if imp.Status != actions.ImportDraft {
		return models.MonitorImport{}, web.Abort(http.StatusNotFound)
	}
	return imp, nil
}

func resolveGroup(r *web.Request, teamID int64, groupID *int64, groupName string) (*int64, *web.Response) {
	name := strings.TrimSpace(groupName)
	if name != "" {
		group, err := actions.FindOrCreateImportGroup(r, teamID, name)
		if err != nil {
			return nil, web.Fail(err)
		}
		return &group.ID, nil
	}
	if groupID == nil || *groupID < 1 {
		return nil, nil
	}
	_, err := model.Query[models.Group]().WhereEq("team_id", teamID).WhereEq("id", *groupID).First(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	return groupID, nil
}
