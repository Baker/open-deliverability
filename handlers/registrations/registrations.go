package registrations

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SignUp struct {
	FirstName            string `json:"first_name"`
	LastName             string `json:"last_name"`
	CompanyName          string `json:"company_name"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *SignUp) Rules() validation.Rules {
	f.CompanyName = str.Squish(f.CompanyName)
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Required, rule.Max(255)),
		rule.Field(&f.LastName, rule.Required, rule.Max(255)),
		rule.Field(&f.CompanyName, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register", nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "register:" + r.IP()
	if _, err := rate.Attempt(r, key, limit); err != nil {
		var tooMany *rate.TooManyAttemptsError
		if errors.As(err, &tooMany) {
			return web.Fail(tooMany.On("email", "Too many registration attempts. Please try again later."))
		}
		return web.Fail(err)
	}

	user, err := actions.Register(r, actions.Registration{
		FirstName:   form.FirstName,
		LastName:    form.LastName,
		CompanyName: form.CompanyName,
		Email:       form.Email,
		Password:    form.Password,
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	if err := auth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("verification.notice")
}
