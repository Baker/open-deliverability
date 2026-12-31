package mails

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/mail"

	"app/models"
)

// ListingAlertLine is one row in a listing alert digest email.
type ListingAlertLine struct {
	Headline       string
	MonitorLabel   string
	Address        string
	Blocklist      string
	ReturnCode     string
	Note           string
	DelistURL      string
	MonitorURL     string
	Duration       string
	FirstSeenClear string
	ConfirmedAt    time.Time
	Grouped        bool
	CurrentState   string
}

type ListingAlertDigest struct {
	TeamName      string
	ListedCount   int
	DelistedCount int
	Listed        []ListingAlertLine
	Initial       []ListingAlertLine
	Delisted      []ListingAlertLine
	Changes       []ListingAlertLine
	DashboardURL  string
	SettingsURL   string
}

func (m ListingAlertDigest) Build() mail.Message {
	return mail.Message{
		Subject: m.subject(),
		View:    "mails.listing-alert-digest",
		Data:    m,
		Headers: map[string]string{},
	}
}

func (m ListingAlertDigest) subject() string {
	total := m.ListedCount + m.DelistedCount
	if total == 1 {
		if line, ok := m.singleLine(); ok {
			return line.subject()
		}
	}
	parts := make([]string, 0, 2)
	if m.ListedCount > 0 {
		parts = append(parts, fmt.Sprintf("%d new listing%s", m.ListedCount, pluralSuffix(m.ListedCount)))
	}
	if m.DelistedCount > 0 {
		parts = append(parts, fmt.Sprintf("%d delisted", m.DelistedCount))
	}
	return fmt.Sprintf("%s: %s", m.TeamName, strings.Join(parts, ", "))
}

func (m ListingAlertDigest) singleLine() (ListingAlertLine, bool) {
	switch {
	case len(m.Changes) == 1 && m.ListedCount+m.DelistedCount <= 1:
		return m.Changes[0], true
	case len(m.Listed) == 1 && m.ListedCount == 1 && m.DelistedCount == 0:
		return m.Listed[0], true
	case len(m.Initial) == 1 && m.ListedCount == 1 && m.DelistedCount == 0:
		return m.Initial[0], true
	case len(m.Delisted) == 1 && m.DelistedCount == 1 && m.ListedCount == 0:
		return m.Delisted[0], true
	default:
		return ListingAlertLine{}, false
	}
}

func (line ListingAlertLine) subject() string {
	label := line.MonitorLabel
	if label == "" || label == line.Address {
		label = line.Address
	} else {
		label = fmt.Sprintf("%s (%s)", label, line.Address)
	}
	if line.Grouped {
		switch line.CurrentState {
		case models.ListingAlertStateClear:
			return fmt.Sprintf("Now clear: %s on %s", label, line.Blocklist)
		case models.ListingAlertStateListed:
			return fmt.Sprintf("Still listed: %s on %s", label, line.Blocklist)
		default:
			return fmt.Sprintf("Listing changes: %s on %s", label, line.Blocklist)
		}
	}
	if strings.Contains(line.Headline, "Already listed") {
		return fmt.Sprintf("Already listed: %s on %s", label, line.Blocklist)
	}
	if strings.Contains(line.Headline, "Confirmed delist") {
		return fmt.Sprintf("Now clear: %s on %s", label, line.Blocklist)
	}
	return fmt.Sprintf("Listed: %s on %s", label, line.Blocklist)
}

func pluralSuffix(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func (line ListingAlertLine) EntryLead() string {
	if line.MonitorLabel == "" || line.MonitorLabel == line.Address {
		return fmt.Sprintf("%s · %s", line.Address, line.Blocklist)
	}
	return fmt.Sprintf("%s · %s · %s", line.MonitorLabel, line.Address, line.Blocklist)
}

func (line ListingAlertLine) ConfirmedLabel() string {
	if line.ConfirmedAt.IsZero() {
		return ""
	}
	return line.ConfirmedAt.Format(time.RFC1123)
}
