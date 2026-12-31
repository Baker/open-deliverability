package actions

import (
	"testing"
)

func TestSummarizeCountsTenPlacementExample(t *testing.T) {
	counts := map[string]int{
		"inbox": 4, "promotions": 2, "spam": 2, "missing": 1, "error": 1,
	}
	summary := SummarizeCounts(counts)
	if summary.Total != 10 {
		t.Fatalf("total = %d, want 10", summary.Total)
	}
	if summary.Provisional {
		t.Fatal("expected a finished test")
	}
	assertRate(t, summary.Rates, "inbox", 40)
	assertRate(t, summary.Rates, "promotions", 20)
	assertRate(t, summary.Rates, "spam", 20)
	assertRate(t, summary.Rates, "missing", 10)
	assertRate(t, summary.Rates, "error", 10)
	if summary.Rates["pending"] != 0 {
		t.Fatalf("pending rate = %v", summary.Rates["pending"])
	}
}

func TestSummarizeCountsProvisionalWithPending(t *testing.T) {
	summary := SummarizeCounts(map[string]int{"inbox": 1, "pending": 2})
	if !summary.Provisional {
		t.Fatal("expected provisional")
	}
	if got := summary.Rates["inbox"]; got < 33.3 || got > 33.4 {
		t.Fatalf("inbox rate = %v, want ~33.3", got)
	}
}

func TestSummarizeCountsZeroPlacementsOmitsRates(t *testing.T) {
	summary := SummarizeCounts(map[string]int{})
	if summary.Total != 0 {
		t.Fatalf("total = %d", summary.Total)
	}
	if summary.Rates != nil {
		t.Fatalf("rates = %#v, want nil", summary.Rates)
	}
}

func TestSummarizeStatusesUnknownBecomesError(t *testing.T) {
	summary := SummarizeStatuses([]string{"inbox", "weird-folder", "weird-folder"})
	if summary.Counts["error"] != 2 || summary.Counts["inbox"] != 1 {
		t.Fatalf("counts = %#v", summary.Counts)
	}
	if summary.Total != 3 {
		t.Fatalf("total = %d", summary.Total)
	}
}

func TestSummarizePlacementRowsByProvider(t *testing.T) {
	rows := []PlacementRow{
		{Status: "inbox", Provider: "gmail"},
		{Status: "promotions", Provider: "gmail"},
		{Status: "spam", Provider: "outlook"},
		{Status: "missing", Provider: "imap"},
	}
	summary := SummarizePlacementRows(rows)
	if summary.Overall.Total != 4 {
		t.Fatalf("overall total = %d", summary.Overall.Total)
	}
	gmail := summary.ByProvider["gmail"]
	if gmail.Total != 2 || gmail.Counts["inbox"] != 1 || gmail.Counts["promotions"] != 1 {
		t.Fatalf("gmail = %#v", gmail)
	}
	assertRate(t, gmail.Rates, "inbox", 50)
	assertRate(t, gmail.Rates, "promotions", 50)
}

func assertRate(t *testing.T, rates map[string]float64, status string, want float64) {
	t.Helper()
	got := rates[status]
	if got != want {
		t.Fatalf("%s rate = %v, want %v", status, got, want)
	}
}
