package models

import (
	"time"

	"go.laravel.com/crypt"
)

type Blocklist struct {
	ID        int64                    `json:"id"`
	Name      string                   `json:"name"`
	Zone      string                   `json:"zone"`
	Kind      string                   `json:"kind"`
	Enabled   bool                     `json:"enabled"`
	DelistURL *string                  `json:"delist_url"`
	QueryZone *crypt.Encrypted[string] `json:"-" db:"query_zone"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`
}
