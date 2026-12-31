package models

import "time"

const (
	ListingEventListed   = "listed"
	ListingEventDelisted = "delisted"

	ListingEventSourceLive      = "live"
	ListingEventSourceBackfill  = "backfill"
	ListingEventSourceInitial   = "initial"
	ListingEventSourceRecovered = "recovered"

	ListingAlertStateListed  = "listed"
	ListingAlertStateClear   = "clear"
	ListingAlertStateUnknown = "unknown"
)

type ListingEvent struct {
	ID           int64      `json:"id"`
	TargetType   string     `json:"target_type"`
	TargetID     int64      `json:"target_id"`
	BlocklistID  int64      `json:"blocklist_id"`
	Kind         string     `json:"kind"`
	Source       string     `json:"source"`
	OccurredAt   time.Time  `json:"occurred_at"`
	DetectedAt   time.Time  `json:"detected_at"`
	NotifiedAt   *time.Time `json:"notified_at"`
	DigestSentAt *time.Time `json:"digest_sent_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	Blocklist *Blocklist `json:"blocklist,omitzero" model:"belongs_to"`
}

func (ListingEvent) EmailableSource(source string) bool {
	switch source {
	case ListingEventSourceLive, ListingEventSourceInitial, ListingEventSourceRecovered:
		return true
	default:
		return false
	}
}

type ListingEventSyncPending struct {
	TargetType  string    `json:"target_type"`
	TargetID    int64     `json:"target_id"`
	BlocklistID int64     `json:"blocklist_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ListingAlertDelivery struct {
	ID                      int64     `json:"id"`
	TargetType              string    `json:"target_type"`
	TargetID                int64     `json:"target_id"`
	BlocklistID             int64     `json:"blocklist_id"`
	LastState               string    `json:"last_state"`
	DeliveredAt             time.Time `json:"delivered_at"`
	AnnouncedListingEventID *int64    `json:"announced_listing_event_id"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}
