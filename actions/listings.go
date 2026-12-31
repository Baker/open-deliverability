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
	// pendingEnd is a clean check that the next check may undo by finding the block again.
	pendingEnd *time.Time
}

// sweepGap joins answers from one check. They land within a few seconds.
// The next check is minutes later.
const sweepGap = time.Minute

func CurrentChecks(checks []models.BlocklistCheck) []models.BlocklistCheck {
	latest := make([]models.BlocklistCheck, 0)
	index := map[int64]int{}
	seen := map[int64]time.Time{}
	for _, check := range checks {
		if check.Blocklist != nil && !check.Blocklist.Enabled {
			continue
		}
		if at, ok := index[check.BlocklistID]; ok && check.CheckedAt.Sub(seen[check.BlocklistID]) < sweepGap {
			seen[check.BlocklistID] = check.CheckedAt
			if check.Status == dnsbl.Listed || latest[at].Status != dnsbl.Listed {
				latest[at] = check
			}
			continue
		}
		seen[check.BlocklistID] = check.CheckedAt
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
	open, closed := listingSpans(checks)

	all := closed
	for _, item := range open {
		if item.pendingEnd != nil {
			ended := *item.pendingEnd
			item.EndedAt = &ended
			item.pendingEnd = nil
		}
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

// listingSpans returns open and finished listings. Open rows may still carry
// pendingEnd; only closed rows have EndedAt set.
func listingSpans(checks []models.BlocklistCheck) (map[int64]*Listing, []Listing) {
	open := map[int64]*Listing{}
	runs := map[int64]*sweep{}
	var closed []Listing
	for i := range checks {
		check := &checks[i]
		run := runs[check.BlocklistID]
		if run != nil && check.CheckedAt.Sub(run.last) >= sweepGap {
			finishSweep(run, open, &closed)
			run = nil
		}
		if run == nil {
			run = newSweep(check)
			runs[check.BlocklistID] = run
		}
		run.add(check)
	}
	for _, run := range runs {
		finishSweep(run, open, &closed)
	}
	return open, closed
}

type sweep struct {
	id      int64
	name    string
	zone    string
	delist  string
	last    time.Time
	listed  bool
	opened  time.Time
	code    string
	clean   bool
	cleared time.Time
}

func newSweep(check *models.BlocklistCheck) *sweep {
	run := &sweep{id: check.BlocklistID, name: "List"}
	if check.Blocklist != nil {
		run.name = check.Blocklist.Name
		run.zone = check.Blocklist.Zone
		run.delist = zoneText(check.Blocklist.DelistURL)
	}
	return run
}

func (run *sweep) add(check *models.BlocklistCheck) {
	run.last = check.CheckedAt
	switch check.Status {
	case dnsbl.Listed:
		if !run.listed {
			run.opened = check.CheckedAt
		}
		run.listed = true
		if check.ReturnCode != nil {
			run.code = *check.ReturnCode
		}
	case dnsbl.Clean:
		if !run.clean {
			run.cleared = check.CheckedAt
		}
		run.clean = true
	}
}

func finishSweep(run *sweep, open map[int64]*Listing, closed *[]Listing) {
	if run.listed {
		current := open[run.id]
		if current == nil {
			item := Listing{Name: run.name, Zone: run.zone, DelistURL: run.delist, StartedAt: run.opened}
			if run.code != "" {
				item.ReturnCode = run.code
				item.Note = resolvers.Note(run.zone, run.code)
			}
			open[run.id] = &item
			return
		}
		current.pendingEnd = nil
		if run.code != "" {
			current.ReturnCode = run.code
			current.Note = resolvers.Note(run.zone, run.code)
		}
		return
	}
	if !run.clean {
		return
	}
	current := open[run.id]
	if current == nil {
		return
	}
	// One clean check is not a delisting. The next check often finds the same block.
	// A second clean check ends it, at the time of the first one.
	if current.pendingEnd != nil {
		ended := *current.pendingEnd
		current.EndedAt = &ended
		current.pendingEnd = nil
		*closed = append(*closed, *current)
		delete(open, run.id)
		return
	}
	cleared := run.cleared
	current.pendingEnd = &cleared
}

func note(check *models.BlocklistCheck) string {
	if check.Blocklist == nil || check.ReturnCode == nil {
		return ""
	}
	return resolvers.Note(check.Blocklist.Zone, *check.ReturnCode)
}
