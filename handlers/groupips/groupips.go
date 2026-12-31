package groupips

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

type StoreIP struct {
	MonitoredIPIDs []int64 `json:"monitored_ip_id"`
}

func (f *StoreIP) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.MonitoredIPIDs, rule.Required.Message("Choose an IP."), rule.Max(500)))
}

func Store(r *web.Request) *web.Response {
	group, failed := groups.Find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.UpdateGroup(&group)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreIP]()
	if err != nil {
		return web.Fail(err)
	}
	ids := chosenIDs(form.MonitoredIPIDs)
	if len(ids) == 0 {
		return web.Invalid("monitored_ip_id", "Choose an IP.")
	}

	ips, err := model.Query[models.MonitoredIP]().WhereEq("team_id", group.TeamID).WhereIn("id", ids).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(ips) != len(ids) {
		return web.Abort(http.StatusNotFound)
	}
	taken, err := model.Related[models.MonitoredIP](&group, "ips").WhereIn("id", ids).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("monitored_ip_id", "That IP is already in this group.")
	}
	if err := model.AttachTo(r, &group, "ips", ids...); err != nil {
		return web.Fail(err)
	}

	notice := "IP added."
	if len(ids) > 1 {
		notice = "IPs added."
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
	ip, err := model.Related[models.MonitoredIP](&group, "ips").FromRoute(r, "monitored_ip")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.DetachFrom(r, &group, "ips", ip.ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "IP removed.")
	return web.RedirectRoute("groups.show", "group", group.ID)
}
