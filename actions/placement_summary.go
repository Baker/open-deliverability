package actions

import "app/models"

// PlacementRow is one seed placement row used for rate math.
type PlacementRow struct {
	Status   string
	Provider string
}

// SummarizePlacementRows builds overall and per-provider placement summaries.
func SummarizePlacementRows(rows []PlacementRow) models.SeedTestPlacementSummary {
	byProvider := map[string][]PlacementRow{}
	for _, row := range rows {
		provider := row.Provider
		if provider == "" {
			provider = "unknown"
		}
		byProvider[provider] = append(byProvider[provider], row)
	}
	out := models.SeedTestPlacementSummary{
		Overall:    SummarizeStatuses(statuses(rows)),
		ByProvider: make(map[string]models.PlacementSummary, len(byProvider)),
	}
	for provider, group := range byProvider {
		out.ByProvider[provider] = SummarizeStatuses(statuses(group))
	}
	return out
}

// SummarizeStatuses turns placement status strings into counts and rates.
func SummarizeStatuses(statuses []string) models.PlacementSummary {
	counts := map[string]int{}
	for _, status := range statuses {
		counts[normalizePlacementStatus(status)]++
	}
	return SummarizeCounts(counts)
}

func normalizePlacementStatus(status string) string {
	for _, known := range models.PlacementStatuses {
		if status == known {
			return status
		}
	}
	return "error"
}

// SummarizeCounts builds a placement summary from status tallies.
func SummarizeCounts(counts map[string]int) models.PlacementSummary {
	if counts == nil {
		counts = map[string]int{}
	}
	total := 0
	provisional := false
	for status, count := range counts {
		total += count
		if status == "pending" && count > 0 {
			provisional = true
		}
	}
	summary := models.PlacementSummary{
		Total:       total,
		Provisional: provisional,
		Counts:      counts,
	}
	if total == 0 {
		return summary
	}
	rates := make(map[string]float64, len(counts))
	for status, count := range counts {
		rates[status] = float64(count) * 100 / float64(total)
	}
	summary.Rates = rates
	return summary
}

func statuses(rows []PlacementRow) []string {
	out := make([]string, len(rows))
	for i, row := range rows {
		out[i] = row.Status
	}
	return out
}
