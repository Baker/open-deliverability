package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/models"
)

func TestDNSHealthViewFromOmitsLookupErrorFields(t *testing.T) {
	checked := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	row := &models.DomainDNSHealth{
		CheckedAt: checked,
		Checks: db.NewJSON(models.DNSHealthChecks{
			MX: models.DNSHealthMX{Status: models.MXStatusError},
		}),
	}
	raw, err := json.Marshal(models.DNSHealthViewFrom(row))
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	mx := decoded["checks"].(map[string]any)["mx"].(map[string]any)
	for _, key := range []string{"error", "err", "reason", "err_reason"} {
		if _, ok := mx[key]; ok {
			t.Fatalf("dns_health prop must not include %q", key)
		}
	}
	if mx["status"] != models.MXStatusError {
		t.Fatalf("status = %v", mx["status"])
	}
}

func TestDNSHealthViewFromIncludesOKRecords(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			MX: models.DNSHealthMX{
				Status:  models.MXStatusOK,
				Records: []models.DNSHealthMXHost{{Host: "mx.example.com", Priority: 10}},
			},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if view == nil || len(view.Checks.MX.Records) != 1 {
		t.Fatalf("view = %#v", view)
	}
}
