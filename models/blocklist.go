package models

import (
	"time"

	"go.laravel.com/crypt"
)

const (
	ZoneHealthUnknown   = "unknown"
	ZoneHealthHealthy   = "healthy"
	ZoneHealthUnhealthy = "unhealthy"
)

const (
	ZoneHealthReasonClean           = "clean"
	ZoneHealthReasonTimeout         = "timeout"
	ZoneHealthReasonError           = "error"
	ZoneHealthReasonPolicy          = "policy"
	ZoneHealthReasonWildcard        = "wildcard"
	ZoneHealthReasonWildcardUncheck = "wildcard_uncheck"
)

type Blocklist struct {
	ID                 int64                    `json:"id"`
	Name               string                   `json:"name"`
	Zone               string                   `json:"zone"`
	Kind               string                   `json:"kind"`
	Enabled            bool                     `json:"enabled"`
	TestTarget         string                   `json:"test_target"`
	ZoneHealthStatus   string                   `json:"zone_health_status"`
	ZoneHealthReason   *string                  `json:"zone_health_reason"`
	ZoneHealthTestedAt *time.Time               `json:"zone_health_tested_at"`
	DelistURL          *string                  `json:"delist_url"`
	QueryZone          *crypt.Encrypted[string] `json:"-" db:"query_zone"`
	CreatedAt          time.Time                `json:"created_at"`
	UpdatedAt          time.Time                `json:"updated_at"`
}
