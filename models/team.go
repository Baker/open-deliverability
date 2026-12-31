package models

import "time"

type Team struct {
	ID                 int64     `json:"id"`
	Name               string    `json:"name"`
	ListingAlertEmails bool      `json:"listing_alert_emails" db:",default"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`

	Users         []User        `json:"users,omitzero" model:"has_many,foreign_key=current_team_id"`
	SeedAddresses []SeedAddress `json:"seed_addresses,omitzero" model:"has_many"`
}
