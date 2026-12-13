package models

import "time"

type Group struct {
	ID          int64     `json:"id"`
	TeamID      int64     `json:"team_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitzero"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Team         *Team             `json:"team,omitzero" model:"belongs_to"`
	IPs          []MonitoredIP     `json:"ips,omitzero" model:"belongs_to_many"`
	Domains      []MonitoredDomain `json:"domains,omitzero" model:"belongs_to_many"`
	IPsCount     *int              `json:"ips_count,omitzero" model:"count"`
	DomainsCount *int              `json:"domains_count,omitzero" model:"count"`
}
