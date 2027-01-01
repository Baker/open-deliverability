package settings

import (
	"context"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type scopeMonitorIP struct {
	ID      int64  `json:"id"`
	Label   string `json:"label"`
	Address string `json:"address"`
}

type scopeMonitorDomain struct {
	ID     int64  `json:"id"`
	Label  string `json:"label"`
	Domain string `json:"domain"`
}

type scopeGroup struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type UpdateForm struct {
	ListingAlertEmails      bool    `json:"listing_alert_emails"`
	ListingAlertScope       string  `json:"listing_alert_scope"`
	ScopeGroupIDs           []int64 `json:"listing_alert_scope_group_id"`
	ScopeMonitoredIPIDs     []int64 `json:"listing_alert_scope_monitored_ip_id"`
	ScopeMonitoredDomainIDs []int64 `json:"listing_alert_scope_monitored_domain_id"`
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ListingAlertEmails),
		rule.Field(&f.ListingAlertScope, rule.Required, rule.In(models.ListingAlertScopeAll, models.ListingAlertScopeSelected)),
		rule.Field(&f.ScopeGroupIDs, scopeIDListRule{}),
		rule.Field(&f.ScopeMonitoredIPIDs, scopeIDListRule{}),
		rule.Field(&f.ScopeMonitoredDomainIDs, scopeIDListRule{}),
	)
}

type scopeIDListRule struct{}

func (scopeIDListRule) Validate(_ context.Context, field validation.Field) error {
	ids, ok := field.Value.([]int64)
	if !ok {
		return nil
	}
	for _, id := range ids {
		if id < 1 {
			return field.Fail("Each selected id must be at least 1.")
		}
	}
	return nil
}

func Show(r *web.Request) *web.Response {
	team, failed := teamForUser(r)
	if failed != nil {
		return failed
	}
	groupIDs, ipIDs, domainIDs, err := scopeSelectionIDs(r, team.ID)
	if err != nil {
		return web.Fail(err)
	}
	groups, err := model.Query[models.Group]().WhereEq("team_id", team.ID).OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	ips, err := model.Query[models.MonitoredIP]().WhereEq("team_id", team.ID).OrderBy("address").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	domains, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", team.ID).OrderBy("domain").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	scopeGroups := make([]scopeGroup, len(groups))
	for i, group := range groups {
		scopeGroups[i] = scopeGroup{ID: group.ID, Name: group.Name}
	}
	scopeIPs := make([]scopeMonitorIP, len(ips))
	for i, ip := range ips {
		scopeIPs[i] = scopeMonitorIP{ID: ip.ID, Label: ip.Label, Address: ip.Address}
	}
	scopeDomains := make([]scopeMonitorDomain, len(domains))
	for i, domain := range domains {
		scopeDomains[i] = scopeMonitorDomain{ID: domain.ID, Label: domain.Label, Domain: domain.Domain}
	}

	return inertia.Render("Settings/Show", inertia.Props{
		"listing_alert_emails":                     team.ListingAlertEmails,
		"listing_alert_scope":                      team.ListingAlertScope,
		"listing_alert_scope_group_ids":            groupIDs,
		"listing_alert_scope_monitored_ip_ids":     ipIDs,
		"listing_alert_scope_monitored_domain_ids": domainIDs,
		"groups":            scopeGroups,
		"monitored_ips":     scopeIPs,
		"monitored_domains": scopeDomains,
		"can_manage":        models.CurrentUser(r).CanRotateSeedAddresses(),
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

	groupIDs := chosenScopeIDs(form.ScopeGroupIDs)
	ipIDs := chosenScopeIDs(form.ScopeMonitoredIPIDs)
	domainIDs := chosenScopeIDs(form.ScopeMonitoredDomainIDs)

	if form.ListingAlertScope == models.ListingAlertScopeSelected {
		if err := validateScopeIDs(r, team.ID, groupIDs, ipIDs, domainIDs); err != nil {
			if err == errScopeOutOfTeam {
				return web.Abort(http.StatusNotFound)
			}
			return web.Fail(err)
		}
	} else {
		groupIDs = nil
		ipIDs = nil
		domainIDs = nil
	}

	team.ListingAlertEmails = form.ListingAlertEmails
	team.ListingAlertScope = form.ListingAlertScope
	if err := actions.SaveTeamListingAlertScope(r, &team, groupIDs, ipIDs, domainIDs); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Settings saved.")
	return web.RedirectRoute("settings.show")
}

func chosenScopeIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	chosen := make([]int64, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		chosen = append(chosen, id)
	}
	return chosen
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
