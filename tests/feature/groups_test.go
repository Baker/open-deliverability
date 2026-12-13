package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsCannotManageGroups(t *testing.T) {
	client := tests.New(t)

	client.Get("/groups").AssertRedirect("/login")
	client.Post("/groups", url.Values{"name": {"Pool"}}).AssertRedirect("/login")
	client.Get("/groups/1").AssertRedirect("/login")
	client.Post("/groups/1", url.Values{"name": {"Pool"}}).AssertRedirect("/login")
	client.Delete("/groups/1").AssertRedirect("/login")
	client.Post("/groups/1/ips", url.Values{"monitored_ip_id": {"1"}}).AssertRedirect("/login")
	client.Delete("/groups/1/ips/1").AssertRedirect("/login")
	client.Post("/groups/1/domains", url.Values{"monitored_domain_id": {"1"}}).AssertRedirect("/login")
	client.Delete("/groups/1/domains/1").AssertRedirect("/login")
}

func TestAUserWithoutATeamCannotManageGroups(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	alone := client.ActingAs(&user)

	alone.Get("/groups").AssertForbidden()
	alone.Post("/groups", url.Values{"name": {"Pool"}}).AssertForbidden()
	alone.Get("/groups/1").AssertForbidden()
	alone.Post("/groups/1", url.Values{"name": {"Pool"}}).AssertForbidden()
	alone.Delete("/groups/1").AssertForbidden()
	alone.Post("/groups/1/ips", url.Values{"monitored_ip_id": {"1"}}).AssertForbidden()
	alone.Delete("/groups/1/ips/1").AssertForbidden()
	alone.Post("/groups/1/domains", url.Values{"monitored_domain_id": {"1"}}).AssertForbidden()
	alone.Delete("/groups/1/domains/1").AssertForbidden()
}

func TestGroupsCollectTheTeamsMonitors(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	other, otherTeam := member(client, false)
	signedIn := client.ActingAs(&user)

	signedIn.Get("/groups").AssertOK().AssertInertia("Groups/Index").AssertProp("groups", []any{})
	signedIn.Post("/groups", url.Values{"name": {"  "}}).AssertInvalid("name")
	signedIn.Post("/groups", url.Values{"name": {"  Shared pool  "}, "description": {"  Edge pool  "}}).AssertRedirectContains("/groups/")

	group, err := model.Query[models.Group]().WhereEq("team_id", team.ID).First(client.Context())
	if err != nil || group.Name != "Shared pool" || group.Description == nil || *group.Description != "Edge pool" {
		t.Fatalf("group = %#v err=%v", group, err)
	}
	show := "/groups/" + itoa(group.ID)
	signedIn.Get(show).AssertOK().AssertProp("group.description", "Edge pool")
	signedIn.Get("/groups").AssertOK().AssertProp("groups.0.description", "Edge pool")
	signedIn.Get("/groups").AssertOK().
		AssertProp("groups.0.name", "Shared pool").
		AssertProp("groups.0.ips_count", 0).
		AssertProp("groups.0.domains_count", 0)
	signedIn.Post(show, url.Values{"name": {"Shared pool"}}).AssertRedirect(show)
	signedIn.Post(show, url.Values{"name": {"Warmup"}}).AssertRedirect(show)
	signedIn.Post("/groups", url.Values{"name": {"Warmup"}}).AssertInvalid("name")
	signedIn.Post("/groups", url.Values{"name": {"warmup"}}).AssertInvalid("name")
	signedIn.Post(show, url.Values{"name": {"  warmup  "}}).AssertRedirect(show)
	signedIn.Post(show, url.Values{"name": {"Warmup"}, "description": {"Shared senders"}}).AssertRedirect(show)
	signedIn.Get(show).AssertOK().AssertProp("group.description", "Shared senders")
	signedIn.Post(show, url.Values{"name": {"Warmup"}, "description": {"  "}}).AssertRedirect(show)
	signedIn.Get(show).AssertOK().AssertPropMissing("group.description")
	client.ActingAs(&other).Post("/groups", url.Values{"name": {"Warmup"}}).AssertRedirectContains("/groups/")
	if n, err := model.Query[models.Group]().WhereEq("name", "Warmup").Count(client.Context()); err != nil || n != 2 {
		t.Fatalf("Warmup groups = %d err=%v", n, err)
	}

	ipv4 := monitorIP(t, client, team, "203.0.113.10", "ipv4", "Edge")
	ipv6 := monitorIP(t, client, team, "2001:db8::1", "ipv6", "")
	spare := monitorIP(t, client, team, "203.0.113.20", "ipv4", "Spare")
	foreign := monitorIP(t, client, otherTeam, "198.51.100.20", "ipv4", "")
	domain := monitorDomain(t, client, team, "news.example", "News")

	signedIn.Get(show).AssertOK().AssertInertia("Groups/Show").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("available_ips", 3).Count("available_domains", 1).Count("group.ips", 0).Count("group.domains", 0)
	})

	signedIn.Post(show+"/ips", url.Values{}).AssertInvalid("monitored_ip_id")
	signedIn.Post(show+"/ips", url.Values{"monitored_ip_id": {""}}).AssertInvalidMessage("monitored_ip_id", "Choose an IP.")
	signedIn.Post(show+"/ips", url.Values{"monitored_ip_id": {"nope"}}).AssertInvalid("monitored_ip_id")
	signedIn.Post(show+"/ips", url.Values{"monitored_ip_id[]": {itoa(ipv4.ID)}}).AssertRedirect(show)
	signedIn.Post(show+"/ips", url.Values{"monitored_ip_id[]": {itoa(ipv6.ID)}}).AssertRedirect(show)
	signedIn.Post(show+"/ips", url.Values{"monitored_ip_id[]": {itoa(ipv4.ID)}}).AssertInvalid("monitored_ip_id")
	signedIn.Post(show+"/ips", url.Values{"monitored_ip_id[]": {itoa(foreign.ID)}}).AssertNotFound()
	signedIn.Post(show+"/domains", url.Values{"monitored_domain_id": {""}}).AssertInvalidMessage("monitored_domain_id", "Choose a domain.")
	signedIn.Post(show+"/domains", url.Values{}).AssertInvalid("monitored_domain_id")
	signedIn.Post(show+"/domains", url.Values{"monitored_domain_id[]": {itoa(domain.ID)}}).AssertRedirect(show)
	signedIn.Post(show+"/domains", url.Values{"monitored_domain_id[]": {itoa(domain.ID)}}).AssertInvalid("monitored_domain_id")
	extra := monitorDomain(t, client, team, "extra.example", "")
	signedIn.Post("/groups", url.Values{"name": {"Zeta"}}).AssertRedirectContains("/groups/")
	both, err := model.Query[models.Group]().WhereEq("team_id", team.ID).WhereEq("name", "Zeta").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	signedIn.Post("/groups/"+itoa(both.ID)+"/ips", url.Values{
		"monitored_ip_id[]": {itoa(ipv4.ID), itoa(spare.ID)},
	}).AssertRedirect("/groups/" + itoa(both.ID))
	signedIn.Post("/groups/"+itoa(both.ID)+"/domains", url.Values{
		"monitored_domain_id[]": {itoa(domain.ID), itoa(extra.ID)},
	}).AssertRedirect("/groups/" + itoa(both.ID))
	client.AssertDatabaseHas("group_monitored_ip", db.Values{"group_id": both.ID, "monitored_ip_id": spare.ID})
	client.AssertDatabaseHas("group_monitored_ip", db.Values{"group_id": both.ID, "monitored_ip_id": ipv4.ID})
	client.AssertDatabaseHas("group_monitored_domain", db.Values{"group_id": both.ID, "monitored_domain_id": domain.ID})
	client.AssertDatabaseHas("group_monitored_domain", db.Values{"group_id": both.ID, "monitored_domain_id": extra.ID})
	signedIn.Delete("/monitored-domains/" + itoa(extra.ID)).AssertRedirect("/monitored-domains")
	signedIn.Delete("/groups/" + itoa(both.ID)).AssertRedirect("/groups")
	gone := monitorDomain(t, client, team, "gone.example", "")
	signedIn.Post(show+"/domains", url.Values{"monitored_domain_id[]": {itoa(gone.ID)}}).AssertRedirect(show)
	signedIn.Delete("/monitored-domains/" + itoa(gone.ID)).AssertRedirect("/monitored-domains")
	client.AssertDatabaseMissing("monitored_domains", db.Values{"id": gone.ID})
	client.AssertDatabaseMissing("group_monitored_domain", db.Values{"monitored_domain_id": gone.ID})
	client.AssertDatabaseHas("group_monitored_domain", db.Values{"group_id": group.ID, "monitored_domain_id": domain.ID})

	client.ActingAs(&other).Get(show).AssertNotFound()
	client.ActingAs(&other).Post(show, url.Values{"name": {"Nope"}}).AssertNotFound()
	client.ActingAs(&other).Delete(show).AssertNotFound()
	client.ActingAs(&other).Post(show+"/ips", url.Values{"monitored_ip_id": {itoa(foreign.ID)}}).AssertNotFound()
	client.ActingAs(&other).Post(show+"/domains", url.Values{"monitored_domain_id": {itoa(domain.ID)}}).AssertNotFound()
	client.ActingAs(&other).Delete(show + "/ips/" + itoa(ipv4.ID)).AssertNotFound()
	client.ActingAs(&other).Delete(show + "/domains/" + itoa(domain.ID)).AssertNotFound()

	signedIn.Get("/groups").AssertOK().AssertInertia("Groups/Index").
		AssertProp("groups.0.name", "Warmup").
		AssertProp("groups.0.ips_count", 2).
		AssertProp("groups.0.domains_count", 1).
		AssertPropMissing("groups.0.ips")
	signedIn.Get(show).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("group.ips", 2).
			Count("group.domains", 1).
			Count("available_ips", 1).
			Count("available_domains", 0).
			Equals("group.ips.0.address", "2001:db8::1").
			Equals("group.ips.1.address", "203.0.113.10").
			Equals("group.domains.0.domain", "news.example").
			Equals("available_ips.0.address", spare.Address)
	})

	signedIn.Post("/groups", url.Values{"name": {"Z pool"}}).AssertRedirectContains("/groups/")
	second, err := model.Query[models.Group]().WhereEq("team_id", team.ID).WhereEq("name", "Z pool").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	signedIn.Post("/groups/"+itoa(second.ID)+"/ips", url.Values{"monitored_ip_id[]": {itoa(ipv4.ID)}}).
		AssertRedirect("/groups/" + itoa(second.ID))

	signedIn.Delete(show + "/ips/" + itoa(spare.ID)).AssertNotFound()
	signedIn.Delete(show + "/ips/" + itoa(ipv4.ID)).AssertRedirect(show)
	client.AssertDatabaseHas("monitored_ips", db.Values{"id": ipv4.ID, "team_id": team.ID})
	client.AssertDatabaseMissing("group_monitored_ip", db.Values{"group_id": group.ID, "monitored_ip_id": ipv4.ID})
	client.AssertDatabaseHas("group_monitored_ip", db.Values{"group_id": second.ID, "monitored_ip_id": ipv4.ID})

	signedIn.Delete("/monitored-ips/" + itoa(ipv6.ID)).AssertRedirect("/monitored-ips")
	client.AssertDatabaseMissing("group_monitored_ip", db.Values{"monitored_ip_id": ipv6.ID})
	client.AssertDatabaseHas("groups", db.Values{"id": group.ID, "name": "Warmup"})

	signedIn.Delete(show + "/domains/" + itoa(domain.ID)).AssertRedirect(show)
	client.AssertDatabaseHas("monitored_domains", db.Values{"id": domain.ID})
	client.AssertDatabaseMissing("group_monitored_domain", db.Values{"monitored_domain_id": domain.ID})

	signedIn.Delete(show).AssertRedirect("/groups")
	client.AssertDatabaseMissing("groups", db.Values{"id": group.ID})
	client.AssertDatabaseHas("monitored_ips", db.Values{"id": ipv4.ID})
	client.AssertDatabaseHas("monitored_domains", db.Values{"id": domain.ID})
}

func TestAMonitorEditsItsLabelAndGroups(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	_, otherTeam := member(client, false)
	signedIn := client.ActingAs(&user)

	signedIn.Post("/groups", url.Values{"name": {"Warmup"}}).AssertRedirectContains("/groups/")
	signedIn.Post("/groups", url.Values{"name": {"Reserve"}}).AssertRedirectContains("/groups/")
	warmup, err := model.Query[models.Group]().WhereEq("team_id", team.ID).WhereEq("name", "Warmup").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	reserve, err := model.Query[models.Group]().WhereEq("team_id", team.ID).WhereEq("name", "Reserve").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	foreign := models.Group{TeamID: otherTeam.ID, Name: "Warmup"}
	if err := model.Create(client.Context(), &foreign); err != nil {
		t.Fatal(err)
	}
	ip := monitorIP(t, client, team, "203.0.113.10", "ipv4", "Edge")
	domain := monitorDomain(t, client, team, "news.example", "News")

	signedIn.Post("/monitored-ips/"+itoa(ip.ID), url.Values{
		"label":      {"Edge west"},
		"group_id[]": {itoa(warmup.ID), itoa(reserve.ID)},
	}).AssertRedirect("/monitored-ips/" + itoa(ip.ID))
	signedIn.Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
		AssertProp("monitor.label", "Edge west").
		AssertProp("monitor.groups.0.name", "Reserve").
		AssertProp("monitor.groups.1.name", "Warmup").
		AssertProp("groups.0.name", "Reserve")
	client.AssertDatabaseHas("group_monitored_ip", db.Values{"group_id": warmup.ID, "monitored_ip_id": ip.ID})
	client.AssertDatabaseHas("group_monitored_ip", db.Values{"group_id": reserve.ID, "monitored_ip_id": ip.ID})

	signedIn.Post("/monitored-ips/"+itoa(ip.ID), url.Values{
		"label":      {"Edge west"},
		"group_id[]": {itoa(foreign.ID)},
	}).AssertNotFound()
	client.AssertDatabaseHas("group_monitored_ip", db.Values{"group_id": warmup.ID, "monitored_ip_id": ip.ID})

	signedIn.Post("/monitored-ips/"+itoa(ip.ID), url.Values{"label": {"Edge"}}).AssertRedirect("/monitored-ips/" + itoa(ip.ID))
	client.AssertDatabaseMissing("group_monitored_ip", db.Values{"monitored_ip_id": ip.ID})

	signedIn.Post("/monitored-domains/"+itoa(domain.ID), url.Values{
		"label":      {"Site"},
		"group_id[]": {itoa(warmup.ID)},
	}).AssertRedirect("/monitored-domains/" + itoa(domain.ID))
	client.AssertDatabaseHas("monitored_domains", db.Values{"id": domain.ID, "label": "Site"})
	client.AssertDatabaseHas("group_monitored_domain", db.Values{"group_id": warmup.ID, "monitored_domain_id": domain.ID})
	signedIn.Post("/monitored-domains/"+itoa(domain.ID), url.Values{
		"label":      {"Site"},
		"group_id[]": {itoa(foreign.ID)},
	}).AssertNotFound()
	client.AssertDatabaseHas("group_monitored_domain", db.Values{"group_id": warmup.ID, "monitored_domain_id": domain.ID})
}

func monitorIP(t *testing.T, client *laraveltest.Client, team models.Team, address, kind, label string) models.MonitoredIP {
	t.Helper()
	ip := models.MonitoredIP{
		TeamID:     team.ID,
		Address:    address,
		Kind:       kind,
		Label:      label,
		LastStatus: "unknown",
	}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	return ip
}

func monitorDomain(t *testing.T, client *laraveltest.Client, team models.Team, name, label string) models.MonitoredDomain {
	t.Helper()
	domain := models.MonitoredDomain{
		TeamID:     team.ID,
		Domain:     name,
		Label:      label,
		LastStatus: "listed",
	}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	return domain
}
