package seedlistexports

import (
	"encoding/csv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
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

	var export strings.Builder
	rows := csv.NewWriter(&export)
	if err := rows.Write([]string{"address", "kind", "provider"}); err != nil {
		return web.Fail(err)
	}
	for _, address := range addresses {
		if err := rows.Write([]string{address.Address, "trigger", ""}); err != nil {
			return web.Fail(err)
		}
	}
	for _, inbox := range inboxes {
		if err := rows.Write([]string{inbox.Address, "panel", inbox.Provider}); err != nil {
			return web.Fail(err)
		}
	}
	rows.Flush()
	if err := rows.Error(); err != nil {
		return web.Fail(err)
	}

	name := "seed-list-" + date.Now(r).Format(time.DateOnly) + ".csv"
	return web.Attachment(name, strings.NewReader(export.String()))
}
