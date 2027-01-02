package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type MonitorImport struct {
	ID        int64            `json:"id"`
	TeamID    int64            `json:"team_id"`
	UserID    int64            `json:"user_id"`
	Kind      string           `json:"kind"`
	Filename  string           `json:"filename"`
	Status    string           `json:"status" db:",default"`
	Label     string           `json:"label" db:",default"`
	GroupIDs  db.JSON[[]int64] `json:"group_ids"`
	Ready     int              `json:"ready" db:",default"`
	Processed int              `json:"processed" db:",default"`
	Imported  int              `json:"imported" db:",default"`
	Skipped   int              `json:"skipped" db:",default"`
	Failure   *string          `json:"failure,omitzero"`
	ClaimedAt *time.Time       `json:"claimed_at,omitzero"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`

	Team *Team              `json:"team,omitzero" model:"belongs_to"`
	Rows []MonitorImportRow `json:"rows,omitzero" model:"has_many"`
}

type MonitorImportRow struct {
	ID              int64     `json:"id"`
	MonitorImportID int64     `json:"monitor_import_id"`
	SourceLine      int       `json:"source_line"`
	RawValue        string    `json:"raw_value"`
	Canonical       string    `json:"canonical" db:",default"`
	Label           string    `json:"label" db:",default"`
	GroupID         *int64    `json:"group_id,omitzero"`
	Status          string    `json:"status"`
	ErrorCategory   *string   `json:"error_category,omitzero"`
	ErrorMessage    *string   `json:"error_message,omitzero"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Import *MonitorImport `json:"import,omitzero" model:"belongs_to,foreign_key=monitor_import_id"`
}

func ViewMonitorImport(imp *MonitorImport) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return belongsToTeam(ctx, user, imp.TeamID)
	}
}

func UpdateMonitorImport(imp *MonitorImport) auth.Ability[User] {
	return ViewMonitorImport(imp)
}
