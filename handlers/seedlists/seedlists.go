package seedlists

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	teamID, _ := user.ActiveTeamID(r)

	addresses, err := actions.EnsureSeedAddresses(r, teamID)
	if err != nil {
		return web.Fail(err)
	}
	inboxes, err := model.Query[models.SeedInbox]().WhereEq("active", true).OrderBy("provider").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	triggers := make([]map[string]any, 0, len(addresses))
	for _, address := range addresses {
		triggers = append(triggers, map[string]any{
			"id":      address.ID,
			"address": address.Address,
		})
	}
	panel := make([]map[string]string, 0, len(inboxes))
	for _, inbox := range inboxes {
		panel = append(panel, map[string]string{
			"provider": inbox.Provider,
			"address":  inbox.Address,
		})
	}

	return inertia.Render("Seeds/List", inertia.Props{
		"triggers":   triggers,
		"panel":      panel,
		"can_rotate": user.CanRotateSeedAddresses(r),
	})
}
