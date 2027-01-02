package monitoredips

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/dnsbl"
	"app/models"
)

type StoreIP struct {
	Label   string `json:"label" transform:"lowercase"`
	Address string `json:"address"`
}

func (f *StoreIP) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Max(255)),
		rule.Field(&f.Address, rule.Required, rule.IP),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	ips, err := model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).OrderBy("address").OrderBy("id").Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}
	latest, err := actions.MonitorImportBanner(r, models.CurrentUser(r), actions.ImportKindIP)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Monitors/IPs", inertia.Props{"ips": ips.WithQueryString(), "import": latest})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	form, err := r.Validate[StoreIP]()
	if err != nil {
		return web.Fail(err)
	}

	kind, err := dnsbl.IPKind(form.Address)
	if err != nil {
		return web.Fail(err)
	}
	taken, err := actions.TeamHasIP(r, teamID, form.Address)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("address", "That IP is already monitored.")
	}
	ip := models.MonitoredIP{TeamID: teamID, Label: form.Label, Address: form.Address, Kind: kind, LastStatus: "unknown"}
	capReached := false
	if err := db.Transaction(r, func(ctx context.Context) error {
		count, err := actions.TeamIPCount(ctx, teamID)
		if err != nil {
			return err
		}
		if count >= actions.MaxMonitorsPerTeam {
			capReached = true
			return nil
		}
		return model.Create(ctx, &ip)
	}); err != nil {
		return web.Fail(err)
	}
	if capReached {
		return web.Invalid("address", "This team already has the maximum number of IPs.")
	}
	inertia.Flash(r, "toast", "IP added.")
	return web.RedirectRoute("monitored-ips.index")
}

func Show(r *web.Request) *web.Response {
	ip, failed := findIP(r)
	if failed != nil {
		return failed
	}
	checks, err := actions.MonitorListingChecks(r, ip.MorphName(), ip.ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.LoadWhere(r, &ip, "groups", func(q *model.Builder[models.Group]) *model.Builder[models.Group] {
		return q.OrderBy("name").OrderBy("id")
	}); err != nil {
		return web.Fail(err)
	}
	groups, err := model.Query[models.Group]().WhereEq("team_id", ip.TeamID).OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if groups == nil {
		groups = []models.Group{}
	}
	return inertia.Render("Monitors/Show", inertia.Props{
		"kind":     "ip",
		"monitor":  ip,
		"groups":   groups,
		"checks":   actions.CurrentChecks(checks),
		"listings": actions.Listings(checks),
	})
}

type UpdateIP struct {
	Label    string  `json:"label" transform:"lowercase"`
	GroupIDs []int64 `json:"group_id"`
}

func (f *UpdateIP) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Label, rule.Max(255)))
}

func Update(r *web.Request) *web.Response {
	ip, failed := findIP(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.UpdateMonitoredIP(&ip)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateIP]()
	if err != nil {
		return web.Fail(err)
	}
	ids := chosenIDs(form.GroupIDs)
	if len(ids) > 0 {
		groups, err := model.Query[models.Group]().WhereEq("team_id", ip.TeamID).WhereIn("id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if len(groups) != len(ids) {
			return web.Abort(http.StatusNotFound)
		}
	}
	ip.Label = form.Label
	if err := model.Save(r, &ip); err != nil {
		return web.Fail(err)
	}
	if _, err := model.Sync(r, &ip, "groups", ids); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "IP updated.")
	return web.RedirectRoute("monitored-ips.show", "monitored_ip", ip.ID)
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
	ip, failed := findIP(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.DeleteMonitoredIP(&ip)); err != nil {
		return web.Fail(err)
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := actions.DeleteMonitorChecks(ctx, ip.MorphName(), ip.ID); err != nil {
			return err
		}
		return model.Delete(ctx, &ip)
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "IP removed.")
	return web.RedirectRoute("monitored-ips.index")
}

func findIP(r *web.Request) (models.MonitoredIP, *web.Response) {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return models.MonitoredIP{}, web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	ip, err := model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).FromRoute(r, "monitored_ip")
	if err != nil {
		return models.MonitoredIP{}, web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewMonitoredIP(&ip)); err != nil {
		return models.MonitoredIP{}, web.Fail(err)
	}
	return ip, nil
}
