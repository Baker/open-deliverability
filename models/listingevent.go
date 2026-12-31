package models

import "time"

const (
	ListingEventListed   = "listed"
	ListingEventDelisted = "delisted"

	// ListingEventSourceLive is a transition observed on a check after prior events exist.
	ListingEventSourceLive = "live"
	// ListingEventSourceBackfill is history rebuilt on first sync or a gap-fill with an older occurred_at.
	ListingEventSourceBackfill = "backfill"
	// ListingEventSourceInitial is the first listed observation when monitoring already found a block.
	ListingEventSourceInitial = "initial"
)

type ListingEvent struct {
	ID          int64      `json:"id"`
	TargetType  string     `json:"target_type"`
	TargetID    int64      `json:"target_id"`
	BlocklistID int64      `json:"blocklist_id"`
	Kind        string     `json:"kind"`
	Source      string     `json:"source"`
	OccurredAt  time.Time  `json:"occurred_at"`
	DetectedAt  time.Time  `json:"detected_at"`
	NotifiedAt  *time.Time `json:"notified_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Blocklist *Blocklist `json:"blocklist,omitzero" model:"belongs_to"`
}
