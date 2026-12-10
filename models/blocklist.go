package models

import "time"

type Blocklist struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Zone      string    `json:"zone"`
	Kind      string    `json:"kind"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
