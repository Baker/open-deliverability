package middleware

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type CurrentTeam struct{}

func (CurrentTeam) Handle(r *web.Request, next web.Next) *web.Response {
	if err := actions.EnsureCurrentTeam(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	return next(r)
}
