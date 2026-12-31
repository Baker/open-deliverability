package mails

import (
	"fmt"
	"time"

	"go.laravel.com/mail"
)

// ListingAlertLine is one row in a listing alert digest email.
type ListingAlertLine struct {
	Headline         string
	MonitorLabel     string
	Address          string
	Blocklist        string
	ReturnCode       string
	Note             string
	DelistURL        string
	Duration         string
	FirstSeenClearAt time.Time
	ConfirmedAt      time.Time
}

type ListingAlertDigest struct {
	TeamName      string
	ListedCount   int
	DelistedCount int
	Listed        []ListingAlertLine
	Delisted      []ListingAlertLine
}

func (m ListingAlertDigest) Build() mail.Message {
	subject := "Blocklist listing update"
	if m.ListedCount > 0 && m.DelistedCount > 0 {
		subject = fmt.Sprintf("%d listing updates and %d confirmed delists", m.ListedCount, m.DelistedCount)
	} else if m.ListedCount > 0 {
		subject = plural(m.ListedCount, "listing update", "listing updates")
	} else if m.DelistedCount > 0 {
		subject = plural(m.DelistedCount, "confirmed delist", "confirmed delists")
	}
	return mail.Message{
		Subject: subject,
		View:    "mails.listing-alert-digest",
		Data:    m,
	}
}

func plural(count int, singular, plural string) string {
	if count == 1 {
		return fmt.Sprintf("1 %s", singular)
	}
	return fmt.Sprintf("%d %s", count, plural)
}

func (line ListingAlertLine) ConfirmedLabel() string {
	if line.ConfirmedAt.IsZero() || line.ConfirmedAt.Equal(line.FirstSeenClearAt) {
		return ""
	}
	return line.ConfirmedAt.Format(time.RFC1123)
}

func (line ListingAlertLine) FirstClearLabel() string {
	if line.FirstSeenClearAt.IsZero() {
		return ""
	}
	return line.FirstSeenClearAt.Format(time.RFC1123)
}
