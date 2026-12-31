package models

import "time"

const (
	ListingEventListed   = "listed"
	ListingEventDelisted = "delisted"
)

type ListingEvent struct {
	ID          int64      `json:"id"`
	TargetType  string     `json:"target_type"`
	TargetID    int64      `json:"target_id"`
	BlocklistID int64      `json:"blocklist_id"`
	Kind        string     `json:"kind"`
	OccurredAt  time.Time  `json:"occurred_at"`
	DetectedAt  time.Time  `json:"detected_at"`
	NotifiedAt  *time.Time `json:"notified_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Blocklist *Blocklist `json:"blocklist,omitzero" model:"belongs_to"`
}
