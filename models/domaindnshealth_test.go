package models_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/models"
)

func TestDNSHealthViewFromNil(t *testing.T) {
	if models.DNSHealthViewFrom(nil) != nil {
		t.Fatal("nil row should yield nil view")
	}
}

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
	for _, key := range []string{"error", "err", "err_reason"} {
		if _, ok := mx[key]; ok {
			t.Fatalf("dns_health prop must not include %q", key)
		}
	}
	if mx["status"] != models.MXStatusError {
		t.Fatalf("status = %v", mx["status"])
	}
	if _, ok := mx["reason"]; ok {
		t.Fatal("generic resolver errors must not expose reason")
	}
}

func TestDNSHealthViewFromIncludesInvalidMXReason(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			MX: models.DNSHealthMX{
				Status: models.MXStatusError,
				Reason: models.MXErrorReasonInvalidNullMX,
			},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if view.Checks.MX.Reason != models.MXErrorReasonInvalidNullMX {
		t.Fatalf("reason = %q", view.Checks.MX.Reason)
	}
}

func TestDNSHealthViewFromIncludesFallbackFamilies(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			MX: models.DNSHealthMX{
				Status: models.MXStatusNone,
				Reason: models.MXNoneReasonNoData,
				Fallback: &models.DNSHealthMXFallback{
					A:    models.DNSHealthMXFallbackFamily{State: models.FallbackFamilyUnchecked},
					AAAA: models.DNSHealthMXFallbackFamily{State: models.FallbackFamilyPresent, Addrs: []string{"2001:db8::1"}},
				},
			},
		}),
	}
	raw, err := json.Marshal(models.DNSHealthViewFrom(row))
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if !strings.Contains(body, "unchecked") || !strings.Contains(body, "2001:db8::1") {
		t.Fatalf("json = %s", raw)
	}
}

func TestDNSHealthViewFromOmitsSPFResolverErrors(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			SPF: models.DNSHealthSPF{Status: models.SPFStatusError},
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
	spf := decoded["checks"].(map[string]any)["spf"].(map[string]any)
	if _, ok := spf["reason"]; ok {
		t.Fatal("generic spf resolver errors must not expose reason")
	}
	if spf["status"] != models.SPFStatusError {
		t.Fatalf("status = %v", spf["status"])
	}
}

func TestDNSHealthViewFromIncludesSPFPermReason(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			SPF: models.DNSHealthSPF{
				Status: models.SPFStatusPermError,
				Reason: models.SPFPermReasonTooManyLookups,
			},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if view.Checks.SPF.Reason != models.SPFPermReasonTooManyLookups {
		t.Fatalf("reason = %q", view.Checks.SPF.Reason)
	}
}

func TestMergeDNSHealthKeepsLastGoodOnSPFError(t *testing.T) {
	prevAt := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	prev := models.DNSHealthChecks{
		SPF: models.DNSHealthSPF{Status: models.SPFStatusOK, Record: "v=spf1 -all"},
	}
	next := models.DNSHealthChecks{
		SPF: models.DNSHealthSPF{Status: models.SPFStatusError},
	}
	got := models.MergeDNSHealthChecks(prev, prevAt, next)
	if got.SPF.LastGood == nil || got.SPF.LastGood.Record != "v=spf1 -all" {
		t.Fatalf("last good = %#v", got.SPF.LastGood)
	}
	if got.SPF.LastGoodAt == nil || !got.SPF.LastGoodAt.Equal(prevAt) {
		t.Fatalf("last good at = %v", got.SPF.LastGoodAt)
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
