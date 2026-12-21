package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestIPImportExpandsRangeAndAppliesGroups(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	group := models.Group{TeamID: team.ID, Name: "edge"}
	if err := model.Create(client.Context(), &group); err != nil {
		t.Fatal(err)
	}

	signedIn := client.ActingAs(&user)
	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "address,label\n203.0.113.0/30,edge\n")).
		AssertRedirect("/monitored-ips/imports/1")

	client.AssertDatabaseCount("monitored_ips", 0)
	client.AssertDatabaseHas("monitor_imports", db.Values{"status": "draft", "ready": 4, "kind": "ip"})

	signedIn.Get("/monitored-ips/imports/1").AssertOK().AssertInertia("Monitors/Import")
	signedIn.Post("/monitored-ips/imports/1/run", url.Values{
		"label":      {"Pool"},
		"group_id[]": {itoa(group.ID)},
	}).AssertRedirect("/monitored-ips/imports/1")

	client.AssertDatabaseCount("monitored_ips", 4)
	client.AssertDatabaseHas("monitored_ips", db.Values{"address": "203.0.113.0", "label": "edge", "kind": "ipv4"})
	client.AssertDatabaseHas("monitored_ips", db.Values{"address": "203.0.113.3", "label": "edge"})
	client.AssertDatabaseCount("group_monitored_ip", 4)
	client.AssertDatabaseHas("monitor_imports", db.Values{"status": "completed", "imported": 4, "processed": 4})
}

func TestIPImportSkipsDuplicatesAndRejectsHugeRanges(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	existing := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.10", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &existing); err != nil {
		t.Fatal(err)
	}

	signedIn := client.ActingAs(&user)
	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "203.0.113.10\n203.0.113.11\n203.0.113.11\nnot-an-ip\n10.0.0.0/15\n")).
		AssertRedirect("/monitored-ips/imports/1")

	signedIn.Post("/monitored-ips/imports/1/run", url.Values{"label": {""}}).AssertRedirect("/monitored-ips/imports/1")
	client.AssertDatabaseCount("monitored_ips", 2)
	client.AssertDatabaseHas("monitored_ips", db.Values{"address": "203.0.113.11"})
	client.AssertDatabaseHas("monitor_import_rows", db.Values{"canonical": "203.0.113.10", "error_category": "already_monitored"})
	client.AssertDatabaseHas("monitor_import_rows", db.Values{"raw_value": "203.0.113.11", "error_category": "duplicate_in_file"})
	client.AssertDatabaseHas("monitor_import_rows", db.Values{"raw_value": "not-an-ip", "error_category": "invalid_address"})
	client.AssertDatabaseHas("monitor_import_rows", db.Values{"raw_value": "10.0.0.0/15", "error_category": "range_too_large"})
}

func TestIPImportRejectsAFileOverTheAddressCap(t *testing.T) {
	client := tests.New(t)
	user, _ := member(client, false)

	client.ActingAs(&user).Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "10.0.0.0/16\n10.1.0.0/16\n")).
		AssertInvalid("file")
	client.AssertDatabaseCount("monitor_imports", 0)
}

func TestDomainImportStripsURLsAndRejectsBadTLDs(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	existing := models.MonitoredDomain{TeamID: team.ID, Domain: "kept.example.com", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &existing); err != nil {
		t.Fatal(err)
	}

	signedIn := client.ActingAs(&user)
	signedIn.Upload("/monitored-domains/import", nil, csvFile("file", "domains.csv", "https://News.Example.com/path\nnews.example.com\nkept.example.com\nexample.invalidtld\n")).
		AssertRedirect("/monitored-domains/imports/1")

	signedIn.Get("/monitored-domains/imports/1").AssertOK().AssertInertia("Monitors/Import")
	signedIn.Post("/monitored-domains/imports/1/run", url.Values{"label": {"News"}}).AssertRedirect("/monitored-domains/imports/1")

	client.AssertDatabaseCount("monitored_domains", 2)
	client.AssertDatabaseHas("monitored_domains", db.Values{"domain": "news.example.com", "label": "news"})
	client.AssertDatabaseMissing("monitored_domains", db.Values{"domain": "example.invalidtld"})
	client.AssertDatabaseHas("monitor_import_rows", db.Values{"canonical": "news.example.com", "error_category": "duplicate_in_file"})
	client.AssertDatabaseHas("monitor_import_rows", db.Values{"canonical": "kept.example.com", "error_category": "already_monitored"})
	client.AssertDatabaseHas("monitor_import_rows", db.Values{"raw_value": "example.invalidtld", "error_category": "invalid_domain"})
}

func TestMonitorImportIsHiddenFromAnotherTeam(t *testing.T) {
	client := tests.New(t)
	owner, _ := member(client, false)
	other, _ := member(client, false)

	client.ActingAs(&owner).Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "203.0.113.10\n")).
		AssertRedirect("/monitored-ips/imports/1")
	client.ActingAs(&other).Get("/monitored-ips/imports/1").AssertNotFound()
	client.ActingAs(&other).Post("/monitored-ips/imports/1/run", url.Values{"label": {"x"}}).AssertNotFound()
}

func TestImportJobProgressCanBeObserved(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user, _ := member(client, false)
	signedIn := client.ActingAs(&user)

	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "203.0.113.10\n203.0.113.11\n")).
		AssertRedirect("/monitored-ips/imports/1")
	signedIn.Post("/monitored-ips/imports/1/run", url.Values{"label": {"edge"}}).AssertRedirect("/monitored-ips/imports/1")

	client.AssertDatabaseCount("monitored_ips", 0)
	client.AssertDatabaseHas("monitor_imports", db.Values{"id": 1, "status": "queued", "ready": 2, "imported": 0})
	queued.AssertPushed(func(job queuetest.Job[jobs.ImportMonitors]) bool {
		return job.Job.ImportID == 1
	})

	client.Attempt(jobs.ImportMonitors{ImportID: 1}).AssertSucceeded()
	client.AssertDatabaseHas("monitor_imports", db.Values{"id": 1, "status": "completed", "imported": 2, "processed": 2})
	client.AssertDatabaseCount("monitored_ips", 2)
}

func TestDomainImportAppliesGroupsAndRejectsBadStarts(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	group := models.Group{TeamID: team.ID, Name: "news"}
	if err := model.Create(client.Context(), &group); err != nil {
		t.Fatal(err)
	}
	_, otherTeam := member(client, false)
	foreign := models.Group{TeamID: otherTeam.ID, Name: "other"}
	if err := model.Create(client.Context(), &foreign); err != nil {
		t.Fatal(err)
	}
	signedIn := client.ActingAs(&user)
	fresh, _ := member(client, false)
	client.ActingAs(&fresh).Upload("/monitored-domains/import", nil, csvFile("file", "domains.csv", "fresh.example.com\n")).
		AssertRedirect("/monitored-domains/imports/1")
	client.ActingAs(&fresh).Get("/monitored-domains/imports/1").AssertOK()

	signedIn.Upload("/monitored-domains/import", nil, csvFile("file", "domains.csv", "news.example.com\nbad.invalidtld\n")).
		AssertRedirect("/monitored-domains/imports/2")
	signedIn.Get("/monitored-domains/imports/2?page=2").AssertOK()
	signedIn.Post("/monitored-domains/imports/2/run", url.Values{
		"label":      {"Desk"},
		"group_id[]": {"0", itoa(group.ID), itoa(group.ID)},
	}).AssertRedirect("/monitored-domains/imports/2")
	client.AssertDatabaseHas("monitored_domains", db.Values{"domain": "news.example.com", "label": "desk"})
	client.AssertDatabaseCount("group_monitored_domain", 1)
	signedIn.Post("/monitored-domains/imports/2/run", url.Values{"label": {"again"}}).AssertRedirect("/monitored-domains/imports/2")
	signedIn.Delete("/monitored-domains/imports/2/lines/1").AssertNotFound()
	signedIn.Delete("/monitored-domains/imports/2/lines/nope").AssertNotFound()
	signedIn.Delete("/monitored-ips/imports/1/lines/0").AssertNotFound()

	signedIn.Upload("/monitored-domains/import", nil, csvFile("file", "domains.csv", "mail.example.com\n")).
		AssertRedirect("/monitored-domains/imports/3")
	signedIn.Post("/monitored-domains/imports/3/run", url.Values{
		"group_id[]": {itoa(foreign.ID)},
	}).AssertNotFound()
	signedIn.Delete("/monitored-domains/imports/3/lines/1").AssertRedirect("/monitored-domains/imports/3")
	signedIn.Post("/monitored-domains/imports/3/run", url.Values{"label": {"mail"}}).AssertInvalid("label")

	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.txt", "203.0.113.10\n")).AssertInvalid("file")
	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "203.0.113.20\n")).
		AssertRedirect("/monitored-ips/imports/4")
	signedIn.Delete("/monitored-ips/imports/4/lines/1").AssertRedirect("/monitored-ips/imports/4")
	signedIn.Post("/monitored-ips/imports/4/run", url.Values{"label": {"edge"}}).AssertInvalid("label")
	signedIn.Get("/monitored-domains/imports/2").AssertOK()
	signedIn.Get("/monitored-ips/imports/4").AssertOK()

	lonely := client.Create(factories.User)
	client.ActingAs(&lonely).Get("/monitored-ips/imports/1").AssertForbidden()
	client.ActingAs(&lonely).Get("/monitored-domains/imports/1").AssertForbidden()
	client.ActingAs(&lonely).Post("/monitored-ips/import", url.Values{}).AssertForbidden()
	client.ActingAs(&lonely).Post("/monitored-domains/import", url.Values{}).AssertForbidden()
	client.ActingAs(&lonely).Delete("/monitored-domains/imports/3/lines/1").AssertForbidden()
	client.ActingAs(&lonely).Delete("/monitored-ips/imports/1/lines/1").AssertForbidden()
}

func csvFile(field, name, body string) webtest.File {
	return webtest.File{Field: field, Name: name, Content: []byte(body)}
}

func TestImportPagesAndRowRemoval(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	group := models.Group{TeamID: team.ID, Name: "edge"}
	if err := model.Create(client.Context(), &group); err != nil {
		t.Fatal(err)
	}
	signedIn := client.ActingAs(&user)

	signedIn.Get("/monitored-ips/import").AssertOK().AssertInertia("Monitors/ImportUpload")
	signedIn.Get("/monitored-domains/import").AssertOK().AssertInertia("Monitors/ImportUpload")
	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "203.0.113.10\n203.0.113.11\n")).
		AssertRedirect("/monitored-ips/imports/1")
	signedIn.Delete("/monitored-ips/imports/1/lines/2").AssertRedirect("/monitored-ips/imports/1")
	client.AssertDatabaseHas("monitor_imports", db.Values{"id": 1, "ready": 1})
	signedIn.Post("/monitored-ips/imports/1/run", url.Values{
		"label":      {"Pool"},
		"group_id[]": {"0", itoa(group.ID), itoa(group.ID)},
	}).AssertRedirect("/monitored-ips/imports/1")
	client.AssertDatabaseHas("monitored_ips", db.Values{"address": "203.0.113.10", "label": "pool"})
	client.AssertDatabaseMissing("monitored_ips", db.Values{"address": "203.0.113.11"})
	client.AssertDatabaseCount("group_monitored_ip", 1)

	signedIn.Post("/monitored-ips/imports/1/run", url.Values{"label": {"again"}}).AssertRedirect("/monitored-ips/imports/1")
	signedIn.Get("/monitored-ips/imports/1").AssertOK().AssertInertia("Monitors/Import")
	imp, err := model.Find[models.MonitorImport](client.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	choices, _, err := actions.ReviewMonitorImport(client.Context(), imp, pagination.Page{})
	if err != nil || choices.CurrentPage() != 1 {
		t.Fatalf("review page = %v err=%v", choices, err)
	}
	past, _, err := actions.ReviewMonitorImport(client.Context(), imp, pagination.Page{Number: 9, Size: 25})
	if err != nil || len(past.Items()) != 0 {
		t.Fatalf("past page = %v err=%v", past, err)
	}
	signedIn.Delete("/monitored-ips/imports/1/lines/2").AssertNotFound()
	client.Attempt(jobs.ImportMonitors{ImportID: 1}).AssertSucceeded()

	signedIn.Upload("/monitored-domains/import", nil, csvFile("file", "domains.csv", "news.example.com\n")).
		AssertRedirect("/monitored-domains/imports/2")
	signedIn.Get("/monitored-domains/imports/2").AssertOK().AssertInertia("Monitors/Import")
	signedIn.Delete("/monitored-domains/imports/2/lines/1").AssertRedirect("/monitored-domains/imports/2")
	signedIn.Post("/monitored-domains/imports/2/run", url.Values{"label": {"news"}}).AssertInvalid("label")
	signedIn.Get("/monitored-ips").AssertOK()
	signedIn.Get("/monitored-domains").AssertOK()
}

func TestImportLineSettingsNormalizeAndCreateAGroup(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	signedIn := client.ActingAs(&user)

	signedIn.Upload("/monitored-domains/import", nil, csvFile("file", "domains.csv", "https://Shop.Example.com/inbox?ref=1\n")).
		AssertRedirect("/monitored-domains/imports/1")

	imp, err := model.Find[models.MonitorImport](client.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	choices, _, err := actions.ReviewMonitorImport(client.Context(), imp, pagination.Page{})
	if err != nil {
		t.Fatal(err)
	}
	if len(choices.Items()) != 1 || choices.Items()[0].Value != "shop.example.com" {
		t.Fatalf("choices = %+v", choices.Items())
	}

	signedIn.Post("/monitored-domains/imports/1/lines/1", url.Values{
		"label":      {"Desk"},
		"group_name": {"News"},
	}).AssertRedirect("/monitored-domains/imports/1")
	client.AssertDatabaseHas("groups", db.Values{"team_id": team.ID, "name": "news"})
	client.AssertDatabaseHas("monitor_import_rows", db.Values{"canonical": "shop.example.com", "label": "desk"})

	group, err := model.Query[models.Group]().WhereEq("team_id", team.ID).WhereEq("name", "news").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("monitor_import_rows", db.Values{"canonical": "shop.example.com", "group_id": group.ID})

	signedIn.Post("/monitored-domains/imports/1/run", url.Values{}).AssertRedirect("/monitored-domains/imports/1")
	client.AssertDatabaseHas("monitored_domains", db.Values{"domain": "shop.example.com", "label": "desk"})
	client.AssertDatabaseHas("group_monitored_domain", db.Values{"group_id": group.ID})

	_, otherTeam := member(client, false)
	foreign := models.Group{TeamID: otherTeam.ID, Name: "other"}
	if err := model.Create(client.Context(), &foreign); err != nil {
		t.Fatal(err)
	}
	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "198.51.100.33/30\n")).
		AssertRedirect("/monitored-ips/imports/2")
	ipImport, err := model.Find[models.MonitorImport](client.Context(), 2)
	if err != nil {
		t.Fatal(err)
	}
	ipChoices, _, err := actions.ReviewMonitorImport(client.Context(), ipImport, pagination.Page{})
	if err != nil {
		t.Fatal(err)
	}
	if len(ipChoices.Items()) != 1 || ipChoices.Items()[0].Value != "198.51.100.32/30" {
		t.Fatalf("ip choices = %+v", ipChoices.Items())
	}
	signedIn.Post("/monitored-ips/imports/2/lines/1", url.Values{
		"group_id": {itoa(foreign.ID)},
	}).AssertNotFound()
}

func TestImportRejectsAForeignGroupAndAMissingFile(t *testing.T) {
	client := tests.New(t)
	user, _ := member(client, false)
	_, otherTeam := member(client, false)
	foreign := models.Group{TeamID: otherTeam.ID, Name: "other"}
	if err := model.Create(client.Context(), &foreign); err != nil {
		t.Fatal(err)
	}
	signedIn := client.ActingAs(&user)
	signedIn.Post("/monitored-ips/import", url.Values{}).AssertInvalid("file")
	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "203.0.113.10\n")).
		AssertRedirect("/monitored-ips/imports/1")
	signedIn.Post("/monitored-ips/imports/1/run", url.Values{
		"group_id[]": {itoa(foreign.ID)},
	}).AssertNotFound()

	lonely := client.Create(factories.User)
	client.ActingAs(&lonely).Get("/monitored-ips/import").AssertForbidden()
	client.ActingAs(&lonely).Get("/monitored-domains/import").AssertForbidden()
	client.ActingAs(&lonely).Get("/imports").AssertForbidden()
}

func TestImportHistoryListsPreviousImports(t *testing.T) {
	client := tests.New(t)
	user, _ := member(client, false)
	other, _ := member(client, false)
	signedIn := client.ActingAs(&user)

	client.Get("/imports").AssertRedirect("/login")

	signedIn.Get("/imports").AssertOK().AssertInertia("Monitors/ImportHistory").
		AssertProp("imports.total", 0)

	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "first.csv", "203.0.113.10\n"))
	first, err := model.Query[models.MonitorImport]().WhereEq("filename", "first.csv").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	signedIn.Post("/monitored-ips/imports/"+itoa(first.ID)+"/run", url.Values{"label": {"edge"}}).
		AssertRedirect("/monitored-ips/imports/" + itoa(first.ID))

	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "second.csv", "203.0.113.11\n"))
	second, err := model.Query[models.MonitorImport]().WhereEq("filename", "second.csv").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	signedIn.Upload("/monitored-domains/import", nil, csvFile("file", "domains.csv", "news.example.com\n"))
	domain, err := model.Query[models.MonitorImport]().WhereEq("filename", "domains.csv").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	signedIn.Get("/imports").AssertOK().AssertInertia("Monitors/ImportHistory").
		AssertProp("imports.total", 3).
		AssertProp("imports.data.0.id", domain.ID).
		AssertProp("imports.data.0.filename", "domains.csv").
		AssertProp("imports.data.0.kind", "domain").
		AssertProp("imports.data.0.status", "draft").
		AssertProp("imports.data.1.id", second.ID).
		AssertProp("imports.data.1.filename", "second.csv").
		AssertProp("imports.data.1.kind", "ip").
		AssertProp("imports.data.1.status", "draft").
		AssertProp("imports.data.2.id", first.ID).
		AssertProp("imports.data.2.filename", "first.csv").
		AssertProp("imports.data.2.kind", "ip").
		AssertProp("imports.data.2.status", "completed").
		AssertProp("imports.data.2.imported", 1)
	signedIn.Get("/monitored-ips/imports/"+itoa(first.ID)).AssertOK().AssertInertia("Monitors/Import").
		AssertProp("import.filename", "first.csv").
		AssertProp("history", "/imports")
	signedIn.Get("/monitored-domains/imports/"+itoa(domain.ID)).AssertOK().AssertInertia("Monitors/Import").
		AssertProp("import.filename", "domains.csv").
		AssertProp("history", "/imports")

	client.ActingAs(&other).Get("/imports").AssertOK().AssertProp("imports.total", 0)

	signedIn.Get("/imports?page=2").AssertRedirect("/imports")
}

func TestImportHistoryPaginatesOlderImports(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	signedIn := client.ActingAs(&user)

	var oldest models.MonitorImport
	for i := 0; i < 26; i++ {
		imp := models.MonitorImport{
			TeamID:   team.ID,
			UserID:   user.ID,
			Kind:     actions.ImportKindIP,
			Filename: "page.csv",
			Status:   actions.ImportDraft,
		}
		if err := model.Create(client.Context(), &imp); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			oldest = imp
		}
	}

	signedIn.Get("/imports").AssertOK().AssertInertia("Monitors/ImportHistory").
		AssertProp("imports.total", 26).
		AssertProp("imports.current_page", 1).
		AssertProp("imports.last_page", 2).
		AssertPropCount("imports.data", 25)
	signedIn.Get("/imports?page=2").AssertOK().AssertInertia("Monitors/ImportHistory").
		AssertProp("imports.current_page", 2).
		AssertPropCount("imports.data", 1).
		AssertProp("imports.data.0.id", oldest.ID)
	signedIn.Get("/imports?page=3").AssertRedirect("/imports?page=2")
}

func TestImportSkipsAnAddressAddedAfterReview(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user, team := member(client, false)
	signedIn := client.ActingAs(&user)
	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "203.0.113.10\n2001:db8::1\n")).
		AssertRedirect("/monitored-ips/imports/1")
	existing := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "203.0.113.10", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &existing); err != nil {
		t.Fatal(err)
	}
	signedIn.Post("/monitored-ips/imports/1/run", url.Values{"label": {"edge"}}).AssertRedirect("/monitored-ips/imports/1")
	queued.AssertPushed(func(job queuetest.Job[jobs.ImportMonitors]) bool { return job.Job.ImportID == 1 })
	client.Attempt(jobs.ImportMonitors{ImportID: 1}).AssertSucceeded()
	client.AssertDatabaseCount("monitored_ips", 2)
	client.AssertDatabaseHas("monitored_ips", db.Values{"address": "2001:db8::1", "kind": "ipv6", "label": "edge"})
	client.AssertDatabaseHas("monitor_imports", db.Values{"id": 1, "status": "completed", "imported": 1, "skipped": 1})
	client.Attempt(jobs.ImportMonitors{ImportID: 99}).AssertFailed()
}

func TestImportBannerStaysUntilDismissedOrReplaced(t *testing.T) {
	client := tests.New(t)
	user, _ := member(client, false)
	other, _ := member(client, false)
	signedIn := client.ActingAs(&user)

	client.Post("/monitored-domains/imports/1/dismissal", nil).AssertRedirect("/login")

	signedIn.Upload("/monitored-domains/import", nil, csvFile("file", "domains.csv", "news.example.com\n")).
		AssertRedirect("/monitored-domains/imports/1")
	signedIn.Get("/monitored-domains").AssertOK().AssertInertia("Monitors/Domains").
		AssertProp("import.filename", "domains.csv").
		AssertProp("import.status", "draft")

	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "203.0.113.10\n")).
		AssertRedirect("/monitored-ips/imports/2")
	signedIn.Post("/monitored-domains/imports/1/dismissal", nil).AssertRedirect("/monitored-domains")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "dismissed_domain_import_id": 1})
	user = reloadUser(t, client, user.ID)
	signedIn = client.ActingAs(&user)
	signedIn.Get("/monitored-domains").AssertOK().AssertInertia("Monitors/Domains").
		AssertProp("import", nil)
	signedIn.Get("/monitored-ips").AssertOK().AssertInertia("Monitors/IPs").
		AssertProp("import.filename", "ips.csv")

	signedIn.Post("/monitored-domains/imports/1/run", url.Values{"label": {"news"}}).
		AssertRedirect("/monitored-domains/imports/1")
	signedIn.Get("/monitored-domains").AssertOK().AssertInertia("Monitors/Domains").
		AssertProp("import", nil)

	client.ActingAs(&other).Post("/monitored-domains/imports/1/dismissal", nil).AssertNotFound()
	signedIn.Post("/monitored-domains/imports/99/dismissal", nil).AssertNotFound()

	signedIn.Upload("/monitored-domains/import", nil, csvFile("file", "later.csv", "later.example.com\n")).
		AssertRedirect("/monitored-domains/imports/3")
	signedIn.Get("/monitored-domains").AssertOK().AssertInertia("Monitors/Domains").
		AssertProp("import.filename", "later.csv")
	signedIn.Post("/monitored-domains/imports/1/dismissal", nil).AssertNotFound()

	signedIn.Post("/monitored-ips/imports/2/dismissal", nil).AssertRedirect("/monitored-ips")
	user = reloadUser(t, client, user.ID)
	signedIn = client.ActingAs(&user)
	signedIn.Get("/monitored-ips").AssertOK().AssertInertia("Monitors/IPs").
		AssertProp("import", nil)
}

func TestImportDismissalsAndLineEditsCoverTheRemainingPaths(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	signedIn := client.ActingAs(&user)
	lonely := client.Create(factories.User)

	client.ActingAs(&lonely).Post("/monitored-ips/imports/1/dismissal", nil).AssertForbidden()
	client.ActingAs(&lonely).Post("/monitored-domains/imports/1/dismissal", nil).AssertForbidden()
	client.ActingAs(&lonely).Post("/monitored-ips/imports/1/lines/1", url.Values{"label": {"edge"}}).AssertForbidden()
	client.ActingAs(&lonely).Post("/monitored-domains/imports/1/lines/1", url.Values{"label": {"news"}}).AssertForbidden()
	if banner, err := actions.MonitorImportBanner(client.Context(), &lonely, actions.ImportKindIP); err != nil || banner != nil {
		t.Fatalf("banner = %v err=%v", banner, err)
	}

	signedIn.Post("/monitored-ips/imports/1/dismissal", nil).AssertNotFound()
	signedIn.Upload("/monitored-ips/import", nil, csvFile("file", "ips.csv", "203.0.113.10\n")).
		AssertRedirect("/monitored-ips/imports/1")
	signedIn.Post("/monitored-ips/imports/99/dismissal", nil).AssertNotFound()

	signedIn.Post("/monitored-domains/import", url.Values{}).AssertInvalid("file")
	signedIn.Upload("/monitored-domains/import", nil, csvFile("file", "domains.txt", "news.example.com\n")).AssertInvalid("file")

	group := models.Group{TeamID: team.ID, Name: "edge"}
	if err := model.Create(client.Context(), &group); err != nil {
		t.Fatal(err)
	}
	signedIn.Post("/monitored-ips/imports/1/lines/1", url.Values{
		"label":      {"Pool"},
		"group_name": {"Edge"},
	}).AssertRedirect("/monitored-ips/imports/1")
	signedIn.Post("/monitored-ips/imports/1/lines/1", url.Values{
		"label":      {"Pool"},
		"group_name": {"Edge"},
	}).AssertRedirect("/monitored-ips/imports/1")
	signedIn.Post("/monitored-ips/imports/1/lines/1", url.Values{
		"label":    {"Pool"},
		"group_id": {itoa(group.ID)},
	}).AssertRedirect("/monitored-ips/imports/1")
	signedIn.Post("/monitored-ips/imports/1/lines/1", url.Values{
		"label":    {"Pool"},
		"group_id": {"0"},
	}).AssertRedirect("/monitored-ips/imports/1")
	signedIn.Post("/monitored-ips/imports/1/lines/9", url.Values{"label": {"missing"}}).AssertNotFound()
	signedIn.Post("/monitored-ips/imports/1/lines/0", url.Values{"label": {"missing"}}).AssertNotFound()
	signedIn.Get("/monitored-ips/imports/1").AssertOK().AssertInertia("Monitors/Import")

	signedIn.Upload("/monitored-domains/import", nil, csvFile("file", "domains.csv", "news.example.com\nbad.invalidtld\n")).
		AssertRedirect("/monitored-domains/imports/2")
	signedIn.Post("/monitored-domains/imports/2/lines/1", url.Values{
		"label":    {"Desk"},
		"group_id": {itoa(group.ID)},
	}).AssertRedirect("/monitored-domains/imports/2")
	signedIn.Post("/monitored-domains/imports/2/lines/1", url.Values{
		"label":    {"Desk"},
		"group_id": {"0"},
	}).AssertRedirect("/monitored-domains/imports/2")
	signedIn.Post("/monitored-domains/imports/2/lines/9", url.Values{"label": {"missing"}}).AssertNotFound()
	signedIn.Post("/monitored-domains/imports/2/lines/0", url.Values{"label": {"missing"}}).AssertNotFound()

	if _, err := db.Table("monitor_import_rows").
		WhereEq("monitor_import_id", 2).
		WhereEq("source_line", 2).
		Update(client.Context(), db.Values{"error_category": "custom_problem", "error_message": nil}); err != nil {
		t.Fatal(err)
	}
	signedIn.Get("/monitored-domains/imports/2").AssertOK().AssertInertia("Monitors/Import")

	queued := models.MonitorImport{
		TeamID:   team.ID,
		UserID:   user.ID,
		Kind:     actions.ImportKindIP,
		Filename: "gone.csv",
		Status:   actions.ImportQueued,
		GroupIDs: db.NewJSON([]int64{group.ID}),
		Ready:    1,
	}
	if err := model.Create(client.Context(), &queued); err != nil {
		t.Fatal(err)
	}
	if err := model.Delete(client.Context(), &group); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.ImportMonitors{ImportID: queued.ID}).AssertFailed()
	failed, err := model.Find[models.MonitorImport](client.Context(), queued.ID)
	if err != nil || failed.Status != actions.ImportFailed || failed.Failure == nil {
		t.Fatalf("failed import = %+v err=%v", failed, err)
	}
}

func reloadUser(t *testing.T, client *laraveltest.Client, id int64) models.User {
	t.Helper()
	user, err := model.Find[models.User](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return user
}
