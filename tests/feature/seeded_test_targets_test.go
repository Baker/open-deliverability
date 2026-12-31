package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/catalog"
	"app/models"
	"app/tests"
)

func TestSeededBlocklistTestTargetsMatchKind(t *testing.T) {
	client := tests.New(t)
	lists, err := model.Query[models.Blocklist]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, list := range lists {
		want := catalog.DefaultTestTarget(list.Zone, list.Kind)
		if list.TestTarget != want {
			t.Fatalf("%s (%s, %s) test_target=%q want %q", list.Name, list.Zone, list.Kind, list.TestTarget, want)
		}
	}
	zen, err := model.Query[models.Blocklist]().WhereEq("zone", "zen.spamhaus.org").WhereEq("kind", "ipv6").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if zen.TestTarget != "::ffff:7f00:2" {
		t.Fatalf("zen ipv6 test_target = %q", zen.TestTarget)
	}
}

func TestSeededBlocklistsSaveUnchangedThroughEdit(t *testing.T) {
	client := tests.New(t)
	admin, _ := member(client, true)
	lists, err := model.Query[models.Blocklist]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, list := range lists {
		values := url.Values{
			"name":        {list.Name},
			"zone":        {list.Zone},
			"kind":        {list.Kind},
			"test_target": {list.TestTarget},
		}
		if list.DelistURL != nil {
			values.Set("delist_url", *list.DelistURL)
		}
		client.ActingAs(&admin).Post("/admin/blocklists/"+itoa(list.ID)+"/edit", values).
			AssertRedirect("/admin/blocklists")
	}
}
