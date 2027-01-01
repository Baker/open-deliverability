package groupdomains

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/groups"
	"app/models"
)

type StoreDomain struct {
	MonitoredDomainIDs []int64 `json:"monitored_domain_id"`
}

func (f *StoreDomain) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.MonitoredDomainIDs, rule.Required.Message("Choose a domain."), rule.Max(500)))
}

func Store(r *web.Request) *web.Response {
	group, failed := groups.Find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.UpdateGroup(&group)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreDomain]()
	if err != nil {
		return web.Fail(err)
	}
	ids := chosenIDs(form.MonitoredDomainIDs)
	if len(ids) == 0 {
		return web.Invalid("monitored_domain_id", "Choose a domain.")
	}

	domains, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", group.TeamID).WhereIn("id", ids).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(domains) != len(ids) {
		return web.Abort(http.StatusNotFound)
	}
	taken, err := model.Related[models.MonitoredDomain](&group, "domains").WhereIn("id", ids).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("monitored_domain_id", "That domain is already in this group.")
	}
	if err := model.AttachTo(r, &group, "domains", ids...); err != nil {
		return web.Fail(err)
	}

	notice := "Domain added."
	if len(ids) > 1 {
		notice = "Domains added."
	}
	inertia.Flash(r, "toast", notice)
	return web.RedirectRoute("groups.show", "group", group.ID)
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
	group, failed := groups.Find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.UpdateGroup(&group)); err != nil {
		return web.Fail(err)
	}
	domain, err := model.Related[models.MonitoredDomain](&group, "domains").FromRoute(r, "monitored_domain")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.DetachFrom(r, &group, "domains", domain.ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Domain removed.")
	return web.RedirectRoute("groups.show", "group", group.ID)
}
