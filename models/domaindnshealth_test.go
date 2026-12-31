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

func TestDNSHealthViewFromMarksStale(t *testing.T) {
	old := time.Now().Add(-2 * time.Hour)
	row := &models.DomainDNSHealth{
		CheckedAt: old,
		Checks: db.NewJSON(models.DNSHealthChecks{
			SPF: models.DNSHealthSPF{Status: models.SPFStatusOK, Record: "v=spf1 -all"},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if view == nil || !view.Stale {
		t.Fatalf("stale = %v", view)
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

func TestDNSHealthViewFromNewSPFPermReasons(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			SPF: models.DNSHealthSPF{
				Status:  models.SPFStatusPermError,
				Reason:  models.SPFPermReasonIncludeNoSPF,
				Records: []string{"v=spf1 -all", "v=spf1 include:x.example -all"},
			},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if view.Checks.SPF.Reason != models.SPFPermReasonIncludeNoSPF {
		t.Fatalf("reason = %q", view.Checks.SPF.Reason)
	}
	if len(view.Checks.SPF.Records) != 2 {
		t.Fatalf("records = %v", view.Checks.SPF.Records)
	}
}

func TestMergeDNSHealthChecksKeepsSPFRecordsOnSnap(t *testing.T) {
	prev := models.DNSHealthChecks{
		SPF: models.DNSHealthSPF{
			Status:  models.SPFStatusOK,
			Record:  "v=spf1 -all",
			Records: []string{"v=spf1 -all"},
		},
	}
	prevAt := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	next := models.DNSHealthChecks{
		SPF: models.DNSHealthSPF{Status: models.SPFStatusError},
	}
	merged := models.MergeDNSHealthChecks(prev, prevAt, next)
	if merged.SPF.LastGood == nil || len(merged.SPF.LastGood.Records) != 1 {
		t.Fatalf("last good = %#v", merged.SPF.LastGood)
	}
}

func TestDNSHealthViewFromMXAndSPFLoopReasons(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			SPF: models.DNSHealthSPF{
				Status: models.SPFStatusPermError,
				Reason: models.SPFPermReasonIncludeLoop,
			},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if view.Checks.SPF.Reason != models.SPFPermReasonIncludeLoop {
		t.Fatalf("reason = %q", view.Checks.SPF.Reason)
	}
}

func TestDNSHealthViewFromDefaultsEmptySPFStatus(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			SPF: models.DNSHealthSPF{},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if view.Checks.SPF.Status != models.SPFStatusUnchecked {
		t.Fatalf("status = %q", view.Checks.SPF.Status)
	}
}

func TestDNSHealthViewFromIncludesSPFWarnings(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			SPF: models.DNSHealthSPF{
				Status:   models.SPFStatusOK,
				Record:   "v=spf1 +all",
				Warnings: []string{models.SPFWarnPlusAll, "internal-only"},
			},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if len(view.Checks.SPF.Warnings) != 1 || view.Checks.SPF.Warnings[0] != models.SPFWarnPlusAll {
		t.Fatalf("warnings = %#v", view.Checks.SPF.Warnings)
	}
}

func TestDNSHealthViewFromDMARCDefaultsMissingStatus(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			DMARC: models.DNSHealthDMARC{Record: "v=DMARC1; p=none"},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if view.Checks.DMARC.Status != models.DMARCStatusMissing {
		t.Fatalf("status = %q", view.Checks.DMARC.Status)
	}
}

func TestDNSHealthViewFromIncludesSPFRedirectIgnoredWarning(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			SPF: models.DNSHealthSPF{
				Status:   models.SPFStatusOK,
				Record:   "v=spf1 -all redirect=other.example",
				Warnings: []string{models.SPFWarnRedirectIgnored},
			},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if len(view.Checks.SPF.Warnings) != 1 || view.Checks.SPF.Warnings[0] != models.SPFWarnRedirectIgnored {
		t.Fatalf("warnings = %#v", view.Checks.SPF.Warnings)
	}
}

func TestMergeDNSHealthKeepsPriorLastGoodOnRepeatedSPFError(t *testing.T) {
	prevAt := time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)
	prevSnap := &models.DNSHealthSPFSnap{Status: models.SPFStatusOK, Record: "v=spf1 -all"}
	prev := models.DNSHealthChecks{
		SPF: models.DNSHealthSPF{
			Status:     models.SPFStatusError,
			LastGood:   prevSnap,
			LastGoodAt: &prevAt,
		},
	}
	next := models.DNSHealthChecks{SPF: models.DNSHealthSPF{Status: models.SPFStatusError}}
	got := models.MergeDNSHealthChecks(prev, prevAt, next)
	if got.SPF.LastGood != prevSnap || got.SPF.LastGoodAt != &prevAt {
		t.Fatalf("last good = %#v at %v", got.SPF.LastGood, got.SPF.LastGoodAt)
	}
}

func TestDNSHealthViewFromIncludesSPFVoidAndLookupCounts(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			SPF: models.DNSHealthSPF{
				Status:      models.SPFStatusOK,
				LookupCount: 4,
				VoidCount:   1,
			},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if view.Checks.SPF.LookupCount != 4 || view.Checks.SPF.VoidCount != 1 {
		t.Fatalf("counts = %d void=%d", view.Checks.SPF.LookupCount, view.Checks.SPF.VoidCount)
	}
}

func TestMergeDNSHealthKeepsPriorLastGoodOnRepeatedMXError(t *testing.T) {
	prevAt := time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)
	prevSnap := &models.DNSHealthMXSnap{Status: models.MXStatusOK}
	prev := models.DNSHealthChecks{
		MX: models.DNSHealthMX{
			Status:     models.MXStatusError,
			LastGood:   prevSnap,
			LastGoodAt: &prevAt,
		},
	}
	next := models.DNSHealthChecks{MX: models.DNSHealthMX{Status: models.MXStatusError}}
	got := models.MergeDNSHealthChecks(prev, prevAt, next)
	if got.MX.LastGood != prevSnap {
		t.Fatalf("last good = %#v", got.MX.LastGood)
	}
}

func TestMergeDNSHealthKeepsLastGoodOnMXError(t *testing.T) {
	prevAt := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	prev := models.DNSHealthChecks{
		MX: models.DNSHealthMX{
			Status:  models.MXStatusOK,
			Records: []models.DNSHealthMXHost{{Host: "mx.example.com", Priority: 10}},
		},
	}
	next := models.DNSHealthChecks{MX: models.DNSHealthMX{Status: models.MXStatusError}}
	got := models.MergeDNSHealthChecks(prev, prevAt, next)
	if got.MX.LastGood == nil || got.MX.LastGood.Status != models.MXStatusOK {
		t.Fatalf("last good = %#v", got.MX.LastGood)
	}
}

func TestDNSHealthViewFromOmitsUncheckedDMARCForLegacyRows(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			MX:  models.DNSHealthMX{Status: models.MXStatusOK},
			SPF: models.DNSHealthSPF{Status: models.SPFStatusOK, Record: "v=spf1 -all"},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if view.Checks.DMARC.Status != models.DMARCStatusUnchecked {
		t.Fatalf("dmarc = %#v", view.Checks.DMARC)
	}
}

func TestDNSHealthViewFromFiltersDMARCWarningsForClient(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			DMARC: models.DNSHealthDMARC{
				Status:   models.DMARCStatusOK,
				Warnings: []string{models.DMARCWarnPartialPct, "not_allowed"},
			},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if len(view.Checks.DMARC.Warnings) != 1 || view.Checks.DMARC.Warnings[0] != models.DMARCWarnPartialPct {
		t.Fatalf("warnings = %#v", view.Checks.DMARC.Warnings)
	}
}

func TestDNSHealthViewFromIncludesDMARCRecordCount(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			DMARC: models.DNSHealthDMARC{
				Status:      models.DMARCStatusMultiple,
				Record:      "v=DMARC1; p=none",
				RecordCount: 2,
			},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if view.Checks.DMARC.RecordCount != 2 {
		t.Fatalf("record_count = %d", view.Checks.DMARC.RecordCount)
	}
}

func TestDNSHealthViewFromIncludesDMARC(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			DMARC: models.DNSHealthDMARC{
				Status: models.DMARCStatusOK,
				Record: "v=DMARC1; p=reject",
				Parsed: &models.DNSHealthDMARCParsed{P: "reject", Pct: 100, Adkim: "r", Aspf: "r"},
			},
		}),
	}
	view := models.DNSHealthViewFrom(row)
	if view.Checks.DMARC.Status != models.DMARCStatusOK {
		t.Fatalf("dmarc = %#v", view.Checks.DMARC)
	}
}

func TestDNSHealthViewFromOmitsDMARCResolverGarbage(t *testing.T) {
	row := &models.DomainDNSHealth{
		Checks: db.NewJSON(models.DNSHealthChecks{
			DMARC: models.DNSHealthDMARC{Status: models.DMARCStatusError, Reason: "not_allowed"},
		}),
	}
	raw, err := json.Marshal(models.DNSHealthViewFrom(row))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "not_allowed") {
		t.Fatalf("leaked reason: %s", raw)
	}
}

func TestMergeDNSHealthKeepsPriorDMARCLastGoodOnRepeatedError(t *testing.T) {
	prevAt := time.Date(2023, 5, 1, 0, 0, 0, 0, time.UTC)
	prevSnap := &models.DNSHealthDMARCSnap{Status: models.DMARCStatusOK, Record: "v=DMARC1; p=reject"}
	prev := models.DNSHealthChecks{
		DMARC: models.DNSHealthDMARC{
			Status:     models.DMARCStatusError,
			LastGood:   prevSnap,
			LastGoodAt: &prevAt,
		},
	}
	next := models.DNSHealthChecks{DMARC: models.DNSHealthDMARC{Status: models.DMARCStatusError}}
	got := models.MergeDNSHealthChecks(prev, prevAt, next)
	if got.DMARC.LastGood != prevSnap {
		t.Fatalf("last good = %#v", got.DMARC.LastGood)
	}
}

func TestMergeDNSHealthKeepsLastGoodOnDMARCError(t *testing.T) {
	prevAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	prev := models.DNSHealthChecks{
		DMARC: models.DNSHealthDMARC{Status: models.DMARCStatusOK, Record: "v=DMARC1; p=reject"},
	}
	next := models.DNSHealthChecks{DMARC: models.DNSHealthDMARC{Status: models.DMARCStatusError, Reason: models.DMARCErrorReasonTimeout}}
	got := models.MergeDNSHealthChecks(prev, prevAt, next)
	if got.DMARC.LastGood == nil || got.DMARC.LastGood.Record == "" {
		t.Fatalf("last good = %#v", got.DMARC)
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
