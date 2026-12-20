package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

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
		"label":    {"Pool"},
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

func csvFile(field, name, body string) webtest.File {
	return webtest.File{Field: field, Name: name, Content: []byte(body)}
}
