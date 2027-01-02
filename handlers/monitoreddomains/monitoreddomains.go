package monitoreddomains

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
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
	Label  string `json:"label" transform:"lowercase"`
	Domain string `json:"domain" transform:"lowercase"`
}

func (f *StoreDomain) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Max(255)),
		rule.Field(&f.Domain, rule.Required, rule.Max(255), rules.Domain{}),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	domains, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).OrderBy("domain").OrderBy("id").Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}
	latest, err := actions.MonitorImportBanner(r, models.CurrentUser(r), actions.ImportKindDomain)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Monitors/Domains", inertia.Props{"domains": domains.WithQueryString(), "import": latest})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	form, err := r.Validate[StoreDomain]()
	if err != nil {
		return web.Fail(err)
	}

	name := strings.Trim(form.Domain, ".")
	taken, err := actions.TeamHasDomain(r, teamID, name)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("domain", "That domain is already monitored.")
	}
	domain := models.MonitoredDomain{
		TeamID:     teamID,
		Label:      form.Label,
		Domain:     name,
		LastStatus: "unknown",
	}
	capReached := false
	if err := db.Transaction(r, func(ctx context.Context) error {
		count, err := actions.TeamDomainCount(ctx, teamID)
		if err != nil {
			return err
		}
		if count >= actions.MaxMonitorsPerTeam {
			capReached = true
			return nil
		}
		return model.Create(ctx, &domain)
	}); err != nil {
		return web.Fail(err)
	}
	if capReached {
		return web.Invalid("domain", "This team already has the maximum number of domains.")
	}
	inertia.Flash(r, "toast", "Domain added.")
	return web.RedirectRoute("monitored-domains.index")
}

func Show(r *web.Request) *web.Response {
	domain, failed := findDomain(r)
	if failed != nil {
		return failed
	}
	checks, err := actions.MonitorListingChecks(r, domain.MorphName(), domain.ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.LoadWhere(r, &domain, "groups", func(q *model.Builder[models.Group]) *model.Builder[models.Group] {
		return q.OrderBy("name").OrderBy("id")
	}); err != nil {
		return web.Fail(err)
	}
	groups, err := model.Query[models.Group]().WhereEq("team_id", domain.TeamID).OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if groups == nil {
		groups = []models.Group{}
	}
	return inertia.Render("Monitors/Show", inertia.Props{
		"kind":     "domain",
		"monitor":  domain,
		"groups":   groups,
		"checks":   actions.CurrentChecks(checks),
		"listings": actions.Listings(checks),
	})
}

type UpdateDomain struct {
	Label    string  `json:"label" transform:"lowercase"`
	GroupIDs []int64 `json:"group_id"`
}

func (f *UpdateDomain) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Label, rule.Max(255)))
}

func Update(r *web.Request) *web.Response {
	domain, failed := findDomain(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.UpdateMonitoredDomain(&domain)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateDomain]()
	if err != nil {
		return web.Fail(err)
	}
	ids := chosenIDs(form.GroupIDs)
	if len(ids) > 0 {
		groups, err := model.Query[models.Group]().WhereEq("team_id", domain.TeamID).WhereIn("id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if len(groups) != len(ids) {
			return web.Abort(http.StatusNotFound)
		}
	}
	domain.Label = form.Label
	if err := model.Save(r, &domain); err != nil {
		return web.Fail(err)
	}
	if _, err := model.Sync(r, &domain, "groups", ids); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Domain updated.")
	return web.RedirectRoute("monitored-domains.show", "monitored_domain", domain.ID)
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

func Destroy(r *web.Request) *web.Response {
	domain, failed := findDomain(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.DeleteMonitoredDomain(&domain)); err != nil {
		return web.Fail(err)
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := actions.DeleteMonitorChecks(ctx, domain.MorphName(), domain.ID); err != nil {
			return err
		}
		return model.Delete(ctx, &domain)
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Domain removed.")
	return web.RedirectRoute("monitored-domains.index")
}

func findDomain(r *web.Request) (models.MonitoredDomain, *web.Response) {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return models.MonitoredDomain{}, web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	domain, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", teamID).FromRoute(r, "monitored_domain")
	if err != nil {
		return models.MonitoredDomain{}, web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewMonitoredDomain(&domain)); err != nil {
		return models.MonitoredDomain{}, web.Fail(err)
	}
	return domain, nil
}
