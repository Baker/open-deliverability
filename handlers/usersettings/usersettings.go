package usersettings

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateEmail struct {
	Email           string `json:"email" transform:"lowercase"`
	CurrentPassword string `json:"current_password"`
}

func (f *UpdateEmail) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			model.Unique[models.User]().Ignore(models.CurrentUser(r)),
		),
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
	), nil
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	return inertia.Render("User/Settings", inertia.Props{
		"email":      user.Email,
		"verified":   user.HasVerifiedEmail(),
		"first_name": user.FirstName,
		"last_name":  user.LastName,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateEmail]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if form.Email == user.Email {
		return web.RedirectRoute("user.settings")
	}

	if err := model.Update(r, user, db.Values{
		"email":             form.Email,
		"email_verified_at": nil,
	}); err != nil {
		return web.Fail(err)
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Check your new email for a confirmation link.")
	return web.RedirectRoute("user.settings")
}
