package catalog_test

import (
	"testing"

	"app/catalog"
)

func TestKeyRequiredMatchesKeyedOperators(t *testing.T) {
	if !catalog.KeyRequired("black.mail.abusix.zone") || !catalog.KeyRequired("sip.invaluement.com") || !catalog.KeyRequired("all.spamrats.com") {
		t.Fatal("expected keyed operators")
	}
	if catalog.KeyRequired("zen.spamhaus.org") {
		t.Fatal("public lists are not keyed")
	}
}
