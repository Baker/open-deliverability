package monitoreddomains

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type StoreDomain struct {
	Label  string `json:"label"`
	Domain string `json:"domain" transform:"lowercase"`
}

func (f *StoreDomain) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Max(255)),
		rule.Field(&f.Domain, rule.Required, rule.Max(255), rules.Domain{}),
	)
}

func Store(r *web.Request) *web.Response {
	teamID, ok := models.CurrentUser(r).TeamID()
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[StoreDomain]()
	if err != nil {
		return web.Fail(err)
	}

	domain := models.MonitoredDomain{
		TeamID:     teamID,
		Label:      form.Label,
		Domain:     strings.Trim(form.Domain, "."),
		LastStatus: "unknown",
	}
	if err := model.Create(r, &domain); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Domain added.")
	return web.RedirectRoute("monitors.index")
}

func Show(r *web.Request) *web.Response {
	domain, failed := findDomain(r)
	if failed != nil {
		return failed
	}
	checks, err := model.Query[models.BlocklistCheck]().
		With("blocklist").
		WhereEq("target_type", domain.MorphName()).
		WhereEq("target_id", domain.ID).
		Oldest("checked_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Monitors/Show", inertia.Props{
		"kind":     "domain",
		"monitor":  domain,
		"checks":   actions.CurrentChecks(checks),
		"listings": actions.Listings(checks),
	})
}

func Destroy(r *web.Request) *web.Response {
	domain, failed := findDomain(r)
	if failed != nil {
		return failed
	}
	if err := model.Delete(r, &domain); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Domain removed.")
	return web.RedirectRoute("monitors.index")
}

func findDomain(r *web.Request) (models.MonitoredDomain, *web.Response) {
	teamID, ok := models.CurrentUser(r).TeamID()
	if !ok {
		return models.MonitoredDomain{}, web.Abort(http.StatusForbidden)
	}
	domain, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).FromRoute(r, "monitored_domain")
	if err != nil {
		return models.MonitoredDomain{}, web.Fail(err)
	}
	return domain, nil
}
