package monitoreddomainimports

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

type UploadDomainImport struct {
	File *web.Upload `json:"file"`
}

func (f *UploadDomainImport) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.File, rule.Extensions("csv"), rule.Max(2048)),
	)
}

type StartDomainImport struct {
	Label    string  `json:"label" transform:"lowercase"`
	GroupIDs []int64 `json:"group_id"`
}

func (f *StartDomainImport) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Label, rule.Max(255)))
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Monitors/ImportUpload", inertia.Props{
		"kind":    "domain",
		"action":  "/monitored-domains/import",
		"back":    "/monitored-domains",
		"history": "/imports",
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	form, err := r.Validate[UploadDomainImport]()
	if err != nil {
		return web.Fail(err)
	}
	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()

	existing, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	domains := make([]string, len(existing))
	for i, domain := range existing {
		domains[i] = domain.Domain
	}
	parsed, err := actions.ParseDomainImport(file, domains)
	if errors.Is(err, actions.ErrImportTooLarge) {
		return web.Invalid("file", "This file expands to more than 65,536 addresses.")
	}
	if err != nil {
		return web.Invalid("file", "The file must be a CSV.")
	}

	imp, err := actions.SaveMonitorImport(r, teamID, models.CurrentUser(r).ID, actions.ImportKindDomain, form.File.Name, parsed)
	if errors.Is(err, actions.ErrTooManyDraftImports) {
		return web.Invalid("file", "This team already has too many draft imports.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/monitored-domains/imports/" + strconv.FormatInt(imp.ID, 10))
}

func Show(r *web.Request) *web.Response {
	imp, failed := findImport(r)
	if failed != nil {
		return failed
	}
	choices, problems, err := actions.ReviewMonitorImport(r, imp, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	groups, err := model.Query[models.Group]().WhereEq("team_id", imp.TeamID).OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if groups == nil {
		groups = []models.Group{}
	}
	return inertia.Render("Monitors/Import", inertia.Props{
		"kind":     "domain",
		"import":   imp,
		"choices":  choices.WithQueryString(),
		"problems": problems,
		"groups":   groups,
		"back":     "/monitored-domains",
		"history":  "/imports",
		"action":   "/monitored-domains/imports/" + strconv.FormatInt(imp.ID, 10) + "/run",
		"review":   "/monitored-domains/imports/" + strconv.FormatInt(imp.ID, 10),
	})
}

func Update(r *web.Request) *web.Response {
	imp, failed := findImport(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.UpdateMonitorImport(&imp)); err != nil {
		return web.Fail(err)
	}
	if imp.Status != actions.ImportDraft {
		return web.Redirect("/monitored-domains/imports/" + strconv.FormatInt(imp.ID, 10))
	}
	form, err := r.Validate[StartDomainImport]()
	if err != nil {
		return web.Fail(err)
	}
	ids := chosenIDs(form.GroupIDs)
	if len(ids) > 0 {
		groups, err := model.Query[models.Group]().WhereEq("team_id", imp.TeamID).WhereIn("id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if len(groups) != len(ids) {
			return web.Abort(http.StatusNotFound)
		}
	}
	if err := actions.RecountMonitorImport(r, &imp); err != nil {
		return web.Fail(err)
	}
	if imp.Ready == 0 {
		return web.Invalid("label", "There is nothing left to import.")
	}
	queued, err := actions.QueueMonitorImport(r, &imp, strings.ToLower(form.Label), ids)
	if err != nil {
		return web.Fail(err)
	}
	if !queued {
		return web.Redirect("/monitored-domains/imports/" + strconv.FormatInt(imp.ID, 10))
	}
	if _, err := queue.Dispatch(r, jobs.ImportMonitors{ImportID: imp.ID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Import started.")
	return web.Redirect("/monitored-domains/imports/" + strconv.FormatInt(imp.ID, 10))
}

func findImport(r *web.Request) (models.MonitorImport, *web.Response) {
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
	if err := auth.Authorize(r, models.ViewMonitorImport(&imp)); err != nil {
		return models.MonitorImport{}, web.Fail(err)
	}
	return imp, nil
}

func chosenIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	chosen := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id < 1 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		chosen = append(chosen, id)
	}
	return chosen
}
