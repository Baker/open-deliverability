package settings

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateForm struct {
	ListingAlertEmails bool `json:"listing_alert_emails"`
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ListingAlertEmails))
}

func Show(r *web.Request) *web.Response {
	team, failed := teamForUser(r)
	if failed != nil {
		return failed
	}
	return inertia.Render("Settings/Show", inertia.Props{
		"listing_alert_emails": team.ListingAlertEmails,
		"can_manage":           models.CurrentUser(r).CanRotateSeedAddresses(),
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.CanRotateSeedAddresses() {
		return web.Abort(http.StatusForbidden)
	}
	team, failed := teamForUser(r)
	if failed != nil {
		return failed
	}
	form, err := r.Validate[UpdateForm]()
	if err != nil {
		return web.Fail(err)
	}

	team.ListingAlertEmails = form.ListingAlertEmails
	if err := model.Save(r, &team); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Settings saved.")
	return web.RedirectRoute("settings.show")
}

func teamForUser(r *web.Request) (models.Team, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return models.Team{}, web.Abort(http.StatusForbidden)
	}
	teamID, ok := user.TeamID()
	if !ok {
		return models.Team{}, web.Abort(http.StatusForbidden)
	}
	team, err := model.Find[models.Team](r, teamID)
	if err != nil {
		return models.Team{}, web.Fail(err)
	}
	return team, nil
}
