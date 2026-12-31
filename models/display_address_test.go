package models_test

import "testing"

import "app/models"

func TestDisplayMonitorAddressUnmapsIPv4Mapped(t *testing.T) {
	if got := models.DisplayMonitorAddress("::ffff:198.18.0.20"); got != "198.18.0.20" {
		t.Fatalf("got %q", got)
	}
}
