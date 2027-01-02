package seedtests

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	tests, err := model.Query[models.SeedTest]().
		WhereEq("team_id", teamID).
		WithCount("placements").
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Seeds/Index", inertia.Props{"tests": tests.WithQueryString()})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	test, err := model.Query[models.SeedTest]().WhereEq("team_id", teamID).FromRoute(r, "seed_test")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewSeedTest(&test)); err != nil {
		return web.Fail(err)
	}
	placements, err := model.Query[models.SeedPlacement]().
		With("seed_inbox").
		WhereEq("seed_test_id", test.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	cards := make([]map[string]any, 0, len(placements))
	for _, placement := range placements {
		provider, address := "", ""
		if placement.SeedInbox != nil {
			provider = placement.SeedInbox.Provider
			address = placement.SeedInbox.Address
		}
		cards = append(cards, map[string]any{
			"id":         placement.ID,
			"provider":   provider,
			"address":    address,
			"status":     placement.Status,
			"folder":     placement.Folder,
			"headers":    placement.Headers,
			"metadata":   placement.Metadata,
			"checked_at": placement.CheckedAt,
		})
	}

	return inertia.Render("Seeds/Show", inertia.Props{
		"test":       test,
		"placements": cards,
	})
}
