package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type MonitoredIP struct {
	ID         int64     `json:"id"`
	TeamID     int64     `json:"team_id"`
	Label      string    `json:"label"`
	Address    string    `json:"address"`
	Kind       string    `json:"kind"`
	LastStatus string    `json:"last_status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Team   *Team            `json:"team,omitzero" model:"belongs_to"`
	Checks []BlocklistCheck `json:"checks,omitzero" model:"morph_many,name=target"`
	Groups []Group          `json:"groups,omitzero" model:"belongs_to_many"`
}

func (*MonitoredIP) blocklistTarget() {}

func (MonitoredIP) MorphName() string { return "monitored_ip" }

func ViewMonitoredIP(ip *MonitoredIP) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return belongsToTeam(ctx, user, ip.TeamID)
	}
}

func UpdateMonitoredIP(ip *MonitoredIP) auth.Ability[User] {
	return ViewMonitoredIP(ip)
}

func DeleteMonitoredIP(ip *MonitoredIP) auth.Ability[User] {
	return ViewMonitoredIP(ip)
}
