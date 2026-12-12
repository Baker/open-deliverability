package models

import "time"

// BlocklistTarget is a monitored IP or domain that a check belongs to.
type BlocklistTarget interface{ blocklistTarget() }

type BlocklistCheck struct {
	ID          int64     `json:"id"`
	BlocklistID int64     `json:"blocklist_id"`
	TargetType  string    `json:"target_type"`
	TargetID    int64     `json:"target_id"`
	Status      string    `json:"status"`
	ReturnCode  *string   `json:"return_code"`
	DurationMS  int64     `json:"duration_ms" db:",default"`
	Error       *string   `json:"error"`
	Note        string    `json:"note,omitempty" db:"-"`
	CheckedAt   time.Time `json:"checked_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Blocklist *Blocklist      `json:"blocklist,omitzero" model:"belongs_to"`
	Target    BlocklistTarget `json:"target,omitzero" model:"morph_to"`
}
