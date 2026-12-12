package monitoredips

import (
	"net/http"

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
	Label   string `json:"label"`
	Address string `json:"address"`
}

func (f *StoreIP) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Max(255)),
		rule.Field(&f.Address, rule.Required, rule.IP),
	)
}

func Store(r *web.Request) *web.Response {
	teamID, ok := models.CurrentUser(r).TeamID()
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[StoreIP]()
	if err != nil {
		return web.Fail(err)
	}

	kind, err := dnsbl.IPKind(form.Address)
	if err != nil {
		return web.Fail(err)
	}
	ip := models.MonitoredIP{TeamID: teamID, Label: form.Label, Address: form.Address, Kind: kind, LastStatus: "unknown"}
	if err := model.Create(r, &ip); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "IP added.")
	return web.RedirectRoute("monitors.index")
}

func Show(r *web.Request) *web.Response {
	ip, failed := findIP(r)
	if failed != nil {
		return failed
	}
	checks, err := model.Query[models.BlocklistCheck]().
		With("blocklist").
		WhereEq("target_type", ip.MorphName()).
		WhereEq("target_id", ip.ID).
		Oldest("checked_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Monitors/Show", inertia.Props{
		"kind":     "ip",
		"monitor":  ip,
		"checks":   actions.CurrentChecks(checks),
		"listings": actions.Listings(checks),
	})
}

func Destroy(r *web.Request) *web.Response {
	ip, failed := findIP(r)
	if failed != nil {
		return failed
	}
	if err := model.Delete(r, &ip); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "IP removed.")
	return web.RedirectRoute("monitors.index")
}

func findIP(r *web.Request) (models.MonitoredIP, *web.Response) {
	teamID, ok := models.CurrentUser(r).TeamID()
	if !ok {
		return models.MonitoredIP{}, web.Abort(http.StatusForbidden)
	}
	ip, err := model.Query[models.MonitoredIP]().WhereEq("team_id", teamID).FromRoute(r, "monitored_ip")
	if err != nil {
		return models.MonitoredIP{}, web.Fail(err)
	}
	return ip, nil
}
