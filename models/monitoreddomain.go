package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type MonitoredDomain struct {
	ID         int64     `json:"id"`
	TeamID     int64     `json:"team_id"`
	Label      string    `json:"label"`
	Domain     string    `json:"domain"`
	LastStatus string    `json:"last_status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Team   *Team            `json:"team,omitzero" model:"belongs_to"`
	Checks []BlocklistCheck `json:"checks,omitzero" model:"morph_many,name=target"`
	Groups []Group          `json:"groups,omitzero" model:"belongs_to_many"`
}

func (*MonitoredDomain) blocklistTarget() {}

func (MonitoredDomain) MorphName() string { return "monitored_domain" }

func ViewMonitoredDomain(domain *MonitoredDomain) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return belongsToTeam(ctx, user, domain.TeamID)
	}
}

func UpdateMonitoredDomain(domain *MonitoredDomain) auth.Ability[User] {
	return ViewMonitoredDomain(domain)
}

func DeleteMonitoredDomain(domain *MonitoredDomain) auth.Ability[User] {
	return ViewMonitoredDomain(domain)
}
