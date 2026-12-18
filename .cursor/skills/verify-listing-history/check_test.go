package listinghistory

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"app/actions"
	"app/models"
)

// A block stays open when a later check finds it again after a single clean
// result. Two clean checks end it at the earlier one. An error changes nothing.
// Answers less than a minute apart are one check, and a listed answer in that
// check wins over a clean one.
//
// The bound is every history of at most five checks, two lists, the answers
// listed, clean, and error, and the gaps 30s, 1m, and 2m. The first check has
// no gap. Histories are already in checked_at order, which is how the monitor
// page loads them. Return codes, disabled lists, and notes are outside this check.

const historyBound = 5

func TestListingHistory(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var checked int
	enumerate(historyBound, func(history []step) {
		checked++
		got := actions.Listings(checks(history, base))
		want := specified(history, base)
		if diff := compare(want, got); diff != "" {
			t.Fatalf("checked %d histories\n%s\n%s", checked, format(history, base), diff)
		}
	})
	if checked == 0 {
		t.Fatal("the checker enumerated nothing")
	}
	t.Logf("checked %d histories", checked)
}

type step struct {
	list   int
	status string
	gap    time.Duration
}

func enumerate(bound int, visit func([]step)) {
	lists := []int{1, 2}
	statuses := []string{"listed", "clean", "error"}
	gaps := []time.Duration{30 * time.Second, time.Minute, 2 * time.Minute}
	var walk func([]step)
	walk = func(history []step) {
		if len(history) > 0 {
			visit(append([]step(nil), history...))
		}
		if len(history) == bound {
			return
		}
		for _, list := range lists {
			for _, status := range statuses {
				choices := gaps
				if len(history) == 0 {
					choices = []time.Duration{0}
				}
				for _, gap := range choices {
					walk(append(history, step{list: list, status: status, gap: gap}))
				}
			}
		}
	}
	walk(nil)
}

func checks(history []step, base time.Time) []models.BlocklistCheck {
	at := base
	rows := make([]models.BlocklistCheck, len(history))
	for i, step := range history {
		at = at.Add(step.gap)
		rows[i] = models.BlocklistCheck{
			BlocklistID: int64(step.list),
			Status:      step.status,
			CheckedAt:   at,
			Blocklist:   &models.Blocklist{ID: int64(step.list), Name: listName(step.list), Zone: listName(step.list), Enabled: true},
		}
	}
	return rows
}

func listName(id int) string {
	if id == 1 {
		return "Zen"
	}
	return "DBL"
}

type outcome struct {
	name  string
	start time.Time
	end   *time.Time
}

// specified is the property, written as the listing each list is allowed to show.
// It is not a transcription of finishSweep.
func specified(history []step, base time.Time) []outcome {
	type run struct {
		open    bool
		start   time.Time
		pending *time.Time
	}
	type sweep struct {
		listed   bool
		clean    bool
		listedAt time.Time
		cleanAt  time.Time
		last     time.Time
		seen     bool
	}
	runs := map[int]*run{}
	sweeps := map[int]*sweep{}
	var closed []outcome
	flush := func(id int) {
		item := sweeps[id]
		if item == nil || !item.seen {
			return
		}
		state := runs[id]
		if state == nil {
			state = &run{}
			runs[id] = state
		}
		switch {
		case item.listed:
			if !state.open {
				state.open = true
				state.start = item.listedAt
			}
			state.pending = nil
		case item.clean && state.open:
			if state.pending != nil {
				ended := *state.pending
				closed = append(closed, outcome{name: listName(id), start: state.start, end: &ended})
				state.open = false
				state.pending = nil
			} else {
				cleared := item.cleanAt
				state.pending = &cleared
			}
		}
		sweeps[id] = nil
	}
	at := base
	for _, step := range history {
		at = at.Add(step.gap)
		item := sweeps[step.list]
		if item != nil && item.seen && at.Sub(item.last) >= time.Minute {
			flush(step.list)
			item = nil
		}
		if item == nil {
			item = &sweep{}
			sweeps[step.list] = item
		}
		item.seen = true
		item.last = at
		if step.status == "listed" && !item.listed {
			item.listed = true
			item.listedAt = at
		}
		if step.status == "clean" && !item.clean {
			item.clean = true
			item.cleanAt = at
		}
	}
	for id := range sweeps {
		flush(id)
	}
	var open []outcome
	for id, state := range runs {
		if !state.open {
			continue
		}
		item := outcome{name: listName(id), start: state.start}
		if state.pending != nil {
			ended := *state.pending
			item.end = &ended
		}
		open = append(open, item)
	}
	all := append(closed, open...)
	sortOutcomes(all)
	return all
}

func sortOutcomes(all []outcome) {
	for i := 1; i < len(all); i++ {
		for j := i; j > 0; j-- {
			if !before(all[j], all[j-1]) {
				break
			}
			all[j], all[j-1] = all[j-1], all[j]
		}
	}
}

func before(a, b outcome) bool {
	if a.start.Equal(b.start) {
		return a.name < b.name
	}
	return a.start.After(b.start)
}

func compare(want []outcome, got []actions.Listing) string {
	if len(want) != len(got) {
		return fmt.Sprintf("got %d listings, want %d\n%s", len(got), len(want), show(want, got))
	}
	for i := range want {
		if got[i].Name != want[i].name || !got[i].StartedAt.Equal(want[i].start) || !sameEnd(got[i].EndedAt, want[i].end) {
			return show(want, got)
		}
	}
	return ""
}

func sameEnd(got, want *time.Time) bool {
	if got == nil || want == nil {
		return got == nil && want == nil
	}
	return got.Equal(*want)
}

func show(want []outcome, got []actions.Listing) string {
	var b strings.Builder
	b.WriteString("got:\n")
	for _, item := range got {
		fmt.Fprintf(&b, "  %s start %s end %s\n", item.Name, item.StartedAt.Format(time.RFC3339), stamp(item.EndedAt))
	}
	b.WriteString("want:\n")
	for _, item := range want {
		fmt.Fprintf(&b, "  %s start %s end %s\n", item.name, item.start.Format(time.RFC3339), stamp(item.end))
	}
	return b.String()
}

func stamp(at *time.Time) string {
	if at == nil {
		return "open"
	}
	return at.Format(time.RFC3339)
}

func format(history []step, base time.Time) string {
	var b strings.Builder
	at := base
	for _, step := range history {
		at = at.Add(step.gap)
		fmt.Fprintf(&b, "  %s %s %s\n", at.Format("15:04:05"), listName(step.list), step.status)
	}
	return b.String()
}
