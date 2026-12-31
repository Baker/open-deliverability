package models

import "time"

type ListingAlertRecipientDelivery struct {
	ID             int64      `json:"id" db:",primarykey"`
	ListingEventID int64      `json:"listing_event_id"`
	UserID         int64      `json:"user_id"`
	SentAt         *time.Time `json:"sent_at,omitempty" db:",tz"`
	Attempts       int        `json:"attempts"`
	LastError      *string    `json:"last_error,omitempty"`
	CreatedAt      time.Time  `json:"created_at" db:",tz"`
	UpdatedAt      time.Time  `json:"updated_at" db:",tz"`
}

func (ListingAlertRecipientDelivery) TableName() string {
	return "listing_alert_recipient_deliveries"
}
