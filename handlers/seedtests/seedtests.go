package seedtests

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	teamID, ok := models.CurrentUser(r).TeamID()
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	tests, err := model.Query[models.SeedTest]().
		WhereEq("team_id", teamID).
		WithCount("placements").
		Latest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Seeds/Index", inertia.Props{"tests": tests})
}

func Show(r *web.Request) *web.Response {
	teamID, ok := models.CurrentUser(r).TeamID()
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	test, err := model.Query[models.SeedTest]().WhereEq("team_id", teamID).FromRoute(r, "seed_test")
	if err != nil {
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
	rows := make([]actions.PlacementRow, 0, len(placements))
	for _, placement := range placements {
		provider, address := "", ""
		if placement.SeedInbox != nil {
			provider = placement.SeedInbox.Provider
			address = placement.SeedInbox.Address
		}
		rows = append(rows, actions.PlacementRow{Status: placement.Status, Provider: provider})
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

	auth := test.AuthenticationResults.V
	headers := test.Headers.V
	alignment := actions.DiagnoseSeedAuthAlignment(test.FromAddress, auth, headers)

	var diagnostics *models.SeedTestDiagnostics
	if test.Diagnostics != nil {
		diagnostics = &test.Diagnostics.V
	}

	listings, err := model.Query[models.SeedLinkListing]().
		With("blocklist").
		WhereEq("seed_test_id", test.ID).
		OrderBy("host").
		OrderBy("blocklist_id").
		OrderBy("lookup_target").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Seeds/Show", inertia.Props{
		"test":                   test,
		"placements":             cards,
		"placement_summary":      actions.SummarizePlacementRows(rows),
		"auth_alignment":         alignment,
		"link_hosts":             actions.PresentSeedLinkHosts(diagnostics),
		"link_hosts_from_domain": alignment.FromDomain,
		"link_blocklists":        actions.PresentSeedLinkBlocklists(r, &test, listings),
		"sending_ip":             actions.PresentSeedSendingIP(&test),
	})
}
