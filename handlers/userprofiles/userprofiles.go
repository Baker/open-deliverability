package userprofiles

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateProfile struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Required, rule.Max(255)),
		rule.Field(&f.LastName, rule.Required, rule.Max(255)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	first := strings.TrimSpace(form.FirstName)
	last := strings.TrimSpace(form.LastName)
	if first == "" {
		return web.Invalid("first_name", "The first name field is required.")
	}
	if last == "" {
		return web.Invalid("last_name", "The last name field is required.")
	}

	user := models.CurrentUser(r)
	if err := model.Update(r, user, db.Values{
		"first_name": first,
		"last_name":  last,
		"name":       first + " " + last,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Name updated.")
	return web.RedirectRoute("user.settings")
}
