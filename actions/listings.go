package actions

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"app/dnsbl"
	"app/dnsbl/resolvers"
	"app/models"
)

type Listing struct {
	Name       string     `json:"name"`
	Zone       string     `json:"zone"`
	ReturnCode string     `json:"return_code,omitempty"`
	Note       string     `json:"note,omitempty"`
	DelistURL  string     `json:"delist_url,omitempty"`
	StartedAt  time.Time  `json:"started_at"`
	EndedAt    *time.Time `json:"ended_at,omitempty"`
}

func CurrentChecks(checks []models.BlocklistCheck) []models.BlocklistCheck {
	latest := make([]models.BlocklistCheck, 0)
	index := map[int64]int{}
	for _, check := range checks {
		if check.Blocklist != nil && !check.Blocklist.Enabled {
			continue
		}
		if at, ok := index[check.BlocklistID]; ok {
			latest[at] = check
			continue
		}
		index[check.BlocklistID] = len(latest)
		latest = append(latest, check)
	}
	slices.SortFunc(latest, func(a, b models.BlocklistCheck) int {
		return cmp.Compare(a.BlocklistID, b.BlocklistID)
	})
	for i := range latest {
		latest[i].Note = note(&latest[i])
	}
	return latest
}

func Listings(checks []models.BlocklistCheck) []Listing {
	open := map[int64]*Listing{}
	var closed []Listing
	for _, check := range checks {
		name, zone, delistURL := "List", "", ""
		if check.Blocklist != nil {
			name, zone = check.Blocklist.Name, check.Blocklist.Zone
			delistURL = zoneText(check.Blocklist.DelistURL)
		}
		switch check.Status {
		case dnsbl.Listed:
			current := open[check.BlocklistID]
			if current == nil {
				item := Listing{Name: name, Zone: zone, DelistURL: delistURL, StartedAt: check.CheckedAt}
				if check.ReturnCode != nil {
					item.ReturnCode = *check.ReturnCode
					item.Note = resolvers.Note(zone, item.ReturnCode)
				}
				open[check.BlocklistID] = &item
				continue
			}
			if check.ReturnCode != nil {
				current.ReturnCode = *check.ReturnCode
				current.Note = resolvers.Note(zone, current.ReturnCode)
			}
		case dnsbl.Clean:
			current := open[check.BlocklistID]
			if current == nil {
				continue
			}
			ended := check.CheckedAt
			current.EndedAt = &ended
			closed = append(closed, *current)
			delete(open, check.BlocklistID)
		}
	}

	all := closed
	for _, item := range open {
		all = append(all, *item)
	}
	slices.SortFunc(all, func(a, b Listing) int {
		if a.StartedAt.Equal(b.StartedAt) {
			return strings.Compare(a.Name, b.Name)
		}
		if a.StartedAt.After(b.StartedAt) {
			return -1
		}
		return 1
	})
	if all == nil {
		return []Listing{}
	}
	return all
}

func note(check *models.BlocklistCheck) string {
	if check.Blocklist == nil || check.ReturnCode == nil {
		return ""
	}
	return resolvers.Note(check.Blocklist.Zone, *check.ReturnCode)
}
