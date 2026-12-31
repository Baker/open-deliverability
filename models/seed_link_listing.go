package models

import "time"

// SeedLinkListing is one DNSBL answer for a link host on a seed test.
type SeedLinkListing struct {
	ID            int64     `json:"id"`
	SeedTestID    int64     `json:"seed_test_id"`
	Host          string    `json:"host"`
	LookupTarget  string    `json:"lookup_target"`
	BlocklistID   int64     `json:"blocklist_id"`
	Status        string    `json:"status"`
	ReturnCode    *string   `json:"return_code,omitempty"`
	ErrorCategory *string   `json:"error_category,omitempty"`
	Note          *string   `json:"note,omitempty"`
	DurationMS    int64     `json:"duration_ms"`
	CheckedAt     time.Time `json:"checked_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	SeedTest  *SeedTest  `json:"seed_test,omitzero" model:"belongs_to"`
	Blocklist *Blocklist `json:"blocklist,omitzero" model:"belongs_to"`
}
