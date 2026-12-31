package models

import (
	"time"

	"go.laravel.com/db"
)

const (
	MXStatusOK     = "ok"
	MXStatusNone   = "none"
	MXStatusNullMX = "null_mx"
	MXStatusError  = "error"
)

type DNSHealthChecks struct {
	MX DNSHealthMX `json:"mx"`
}

type DNSHealthMX struct {
	Status  string            `json:"status"`
	Records []DNSHealthMXHost `json:"records,omitempty"`
}

type DNSHealthMXHost struct {
	Host     string `json:"host"`
	Priority uint16 `json:"priority"`
}

type DomainDNSHealth struct {
	ID                int64                    `json:"id"`
	MonitoredDomainID int64                    `json:"monitored_domain_id"`
	CheckedAt         time.Time                `json:"checked_at"`
	Checks            db.JSON[DNSHealthChecks] `json:"checks"`
	CreatedAt         time.Time                `json:"created_at"`
	UpdatedAt         time.Time                `json:"updated_at"`

	MonitoredDomain *MonitoredDomain `json:"monitored_domain,omitzero" model:"belongs_to"`
}

// DNSHealthView is the dns_health prop for the domain monitor page. Lookup error
// text stays server-side only; never add resolver err strings to this shape.
type DNSHealthView struct {
	CheckedAt time.Time       `json:"checked_at"`
	Checks    DNSHealthChecks `json:"checks"`
}

func DNSHealthViewFrom(row *DomainDNSHealth) *DNSHealthView {
	if row == nil {
		return nil
	}
	mx := row.Checks.V.MX
	safe := DNSHealthMX{Status: mx.Status}
	if mx.Status == MXStatusOK && len(mx.Records) > 0 {
		safe.Records = mx.Records
	}
	return &DNSHealthView{
		CheckedAt: row.CheckedAt,
		Checks:    DNSHealthChecks{MX: safe},
	}
}
