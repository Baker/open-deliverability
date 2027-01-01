package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
)

type SeedInbox struct {
	ID         int64                      `json:"id"`
	Provider   string                     `json:"provider"`
	Address    string                     `json:"address"`
	Host       string                     `json:"host"`
	Port       int                        `json:"port"`
	Encryption string                     `json:"encryption"`
	Username   string                     `json:"username"`
	Password   crypt.Encrypted[string]    `json:"-" db:"password"`
	Folders    db.JSON[map[string]string] `json:"folders"`
	Active     bool                       `json:"active"`
	CreatedAt  time.Time                  `json:"created_at"`
	UpdatedAt  time.Time                  `json:"updated_at"`
}

type SeedAddress struct {
	ID        int64     `json:"id"`
	TeamID    int64     `json:"team_id"`
	Address   string    `json:"address"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Team *Team `json:"team,omitzero" model:"belongs_to"`
}

func RotateSeedAddress(address *SeedAddress) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if err := belongsToTeam(ctx, user, address.TeamID); err != nil {
			return err
		}
		return auth.Allow(user.CanRotateSeedAddresses(ctx))
	}
}

type SeedTest struct {
	ID                    int64                        `json:"id"`
	TeamID                int64                        `json:"team_id"`
	SeedAddressID         int64                        `json:"seed_address_id"`
	MessageID             string                       `json:"message_id"`
	FromAddress           string                       `json:"from_address"`
	Subject               string                       `json:"subject"`
	ReceivedAt            time.Time                    `json:"received_at"`
	Headers               db.JSON[map[string][]string] `json:"headers"`
	AuthenticationResults db.JSON[map[string]any]      `json:"authentication_results"`
	TextPreview           *string                      `json:"text_preview"`
	Status                string                       `json:"status"`
	CreatedAt             time.Time                    `json:"created_at"`
	UpdatedAt             time.Time                    `json:"updated_at"`

	Team            *Team           `json:"team,omitzero" model:"belongs_to"`
	SeedAddress     *SeedAddress    `json:"seed_address,omitzero" model:"belongs_to"`
	Placements      []SeedPlacement `json:"placements,omitzero" model:"has_many"`
	PlacementsCount int             `json:"placements_count" model:"count"`
}

type PlacementMetadata struct {
	InternalDate *time.Time `json:"internal_date,omitempty"`
	Flags        []string   `json:"flags,omitempty"`
	Labels       []string   `json:"labels,omitempty"`
	Size         uint32     `json:"size,omitempty"`
}

type SeedPlacement struct {
	ID          int64                        `json:"id"`
	SeedTestID  int64                        `json:"seed_test_id"`
	SeedInboxID int64                        `json:"seed_inbox_id"`
	Status      string                       `json:"status"`
	Folder      *string                      `json:"folder"`
	Metadata    db.JSON[PlacementMetadata]   `json:"metadata"`
	Headers     db.JSON[map[string][]string] `json:"headers"`
	CheckedAt   *time.Time                   `json:"checked_at"`
	CreatedAt   time.Time                    `json:"created_at"`
	UpdatedAt   time.Time                    `json:"updated_at"`

	SeedTest  *SeedTest  `json:"seed_test,omitzero" model:"belongs_to"`
	SeedInbox *SeedInbox `json:"seed_inbox,omitzero" model:"belongs_to"`
}

func ViewSeedTest(test *SeedTest) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return belongsToTeam(ctx, user, test.TeamID)
	}
}
