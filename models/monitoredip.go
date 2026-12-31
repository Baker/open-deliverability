package models

import "time"

type MonitoredIP struct {
	ID         int64     `json:"id"`
	TeamID     int64     `json:"team_id"`
	Label      string    `json:"label"`
	Address    string    `json:"address"`
	Kind       string    `json:"kind"`
	LastStatus string    `json:"last_status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Team       *Team            `json:"team,omitzero" model:"belongs_to"`
	Checks     []BlocklistCheck `json:"checks,omitzero" model:"morph_many,name=target"`
	Groups     []Group          `json:"groups,omitzero" model:"belongs_to_many"`
	ReverseDNS *IPReverseDNS    `json:"reverse_dns,omitzero" model:"has_one"`
}

func (*MonitoredIP) blocklistTarget() {}

func (MonitoredIP) MorphName() string { return "monitored_ip" }
