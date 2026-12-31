package models

import (
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
)

type SeedInbox struct {
	ID         int64                      `json:"id"`
	Provider   string                     `json:"provider"`
	Address    string                     `json:"address"`
	Host       string                     `json:"host"`
	Port       int                        `json:"port"`
	Encryption string                     `json:"encryption"`
	Username   string                     `json:"username"`
	Password   crypt.Encrypted[string]    `json:"-" db:"password"`
	Folders    db.JSON[map[string]string] `json:"folders"`
	Active     bool                       `json:"active"`
	CreatedAt  time.Time                  `json:"created_at"`
	UpdatedAt  time.Time                  `json:"updated_at"`
}

type SeedAddress struct {
	ID        int64     `json:"id"`
	TeamID    int64     `json:"team_id"`
	Address   string    `json:"address"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Team *Team `json:"team,omitzero" model:"belongs_to"`
}

type SeedTest struct {
	ID                     int64                         `json:"id"`
	TeamID                 int64                         `json:"team_id"`
	SeedAddressID          int64                         `json:"seed_address_id"`
	MessageID              string                        `json:"message_id"`
	FromAddress            string                        `json:"from_address"`
	Subject                string                        `json:"subject"`
	ReceivedAt             time.Time                     `json:"received_at"`
	Headers                db.JSON[map[string][]string]  `json:"headers"`
	AuthenticationResults  db.JSON[map[string]any]       `json:"authentication_results"`
	TextPreview            *string                       `json:"text_preview"`
	Diagnostics            *db.JSON[SeedTestDiagnostics] `json:"diagnostics"`
	Status                 string                        `json:"status"`
	LinkBlocklistScannedAt *time.Time                    `json:"link_blocklist_scanned_at"`
	CreatedAt              time.Time                     `json:"created_at"`
	UpdatedAt              time.Time                     `json:"updated_at"`

	Team            *Team             `json:"team,omitzero" model:"belongs_to"`
	LinkListings    []SeedLinkListing `json:"link_listings,omitzero" model:"has_many"`
	SeedAddress     *SeedAddress      `json:"seed_address,omitzero" model:"belongs_to"`
	Placements      []SeedPlacement   `json:"placements,omitzero" model:"has_many"`
	PlacementsCount int               `json:"placements_count" model:"count"`
}

type PlacementMetadata struct {
	InternalDate *time.Time `json:"internal_date,omitempty"`
	Flags        []string   `json:"flags,omitempty"`
	Labels       []string   `json:"labels,omitempty"`
	Size         uint32     `json:"size,omitempty"`
}

type SeedPlacement struct {
	ID          int64                        `json:"id"`
	SeedTestID  int64                        `json:"seed_test_id"`
	SeedInboxID int64                        `json:"seed_inbox_id"`
	Status      string                       `json:"status"`
	Folder      *string                      `json:"folder"`
	Metadata    db.JSON[PlacementMetadata]   `json:"metadata"`
	Headers     db.JSON[map[string][]string] `json:"headers"`
	CheckedAt   *time.Time                   `json:"checked_at"`
	CreatedAt   time.Time                    `json:"created_at"`
	UpdatedAt   time.Time                    `json:"updated_at"`

	SeedTest  *SeedTest  `json:"seed_test,omitzero" model:"belongs_to"`
	SeedInbox *SeedInbox `json:"seed_inbox,omitzero" model:"belongs_to"`
}

// SeedTestDiagnostics is a versioned JSON document on seed_tests.diagnostics so later
// diagnostics (link blocklists, sending IP, etc.) can add keys without new migrations.
type SeedTestDiagnostics struct {
	Version   int            `json:"version"`
	LinkHosts *SeedLinkHosts `json:"link_hosts,omitempty"`
	SendingIP *SeedSendingIP `json:"sending_ip,omitempty"`
}

// SeedSendingIP is the mail client IP reported by the inbound webhook SPF result.
type SeedSendingIP struct {
	Address string               `json:"address"`
	Family  string               `json:"family,omitempty"`
	FCrDNS  *SeedSendingIPFCrDNS `json:"fcrdns,omitempty"`
}

// SeedSendingIPFCrDNS stores forward-confirmed reverse DNS for the sending IP.
type SeedSendingIPFCrDNS struct {
	Status       string    `json:"status"`
	PTRNames     []string  `json:"ptr_names,omitempty"`
	ConfirmedPTR string    `json:"confirmed_ptr,omitempty"`
	UncheckedPTR int       `json:"unchecked_ptr,omitempty"`
	ErrorMessage string    `json:"error_message,omitempty"`
	CheckedAt    time.Time `json:"checked_at"`
}

// SeedLinkHosts lists normalized link hosts derived at ingest from text and HTML bodies.
type SeedLinkHosts struct {
	Hosts   []SeedLinkHost `json:"hosts"`
	Omitted int            `json:"omitted,omitempty"`
}

// SeedLinkHost is one deduplicated hostname or public IP seen in message bodies.
type SeedLinkHost struct {
	Host          string `json:"host"`
	Count         int    `json:"count"`
	IsIP          bool   `json:"is_ip"`
	SameOrgAsFrom bool   `json:"same_org_as_from"`
}

// PlacementStatuses are the folder outcomes shown on seed test pages.
var PlacementStatuses = []string{
	"inbox", "promotions", "social", "updates", "spam", "missing", "pending", "error",
}

// PlacementSummary is inbox-folder counts and share-of-all-placements rates.
type PlacementSummary struct {
	Total       int                `json:"total"`
	Provisional bool               `json:"provisional"`
	Counts      map[string]int     `json:"counts"`
	Rates       map[string]float64 `json:"rates,omitempty"`
}

// SeedTestPlacementSummary is the overall tally plus per-provider splits.
type SeedTestPlacementSummary struct {
	Overall    PlacementSummary            `json:"overall"`
	ByProvider map[string]PlacementSummary `json:"by_provider"`
}
