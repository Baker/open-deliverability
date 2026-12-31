package models

import "time"

type ListingSyncWatermark struct {
	ID                int64     `json:"id"`
	TargetType        string    `json:"target_type"`
	TargetID          int64     `json:"target_id"`
	BlocklistID       int64     `json:"blocklist_id"`
	LastSyncedCheckID int64     `json:"last_synced_check_id"`
	LastSyncedAt      time.Time `json:"last_synced_at"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
