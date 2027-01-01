package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
	"app/services"
)

// SeedAddressCount is how many active trigger addresses a brand keeps.
const SeedAddressCount = 4

type Registration struct {
	FirstName   string
	LastName    string
	CompanyName string
	Email       string
	Password    string
}

func (form Registration) FullName() string {
	return strings.TrimSpace(form.FirstName + " " + form.LastName)
}

func Register(ctx context.Context, form Registration) (models.User, error) {
	hashed, err := hash.Make(ctx, form.Password)
	if err != nil {
		return models.User{}, err
	}

	var user models.User
	for range 3 {
		user, err = db.TransactionValue(ctx, func(ctx context.Context) (models.User, error) {
			return register(ctx, form, hashed)
		})
		if err == nil || !db.IsUniqueViolation(err) {
			return user, err
		}
	}
	return user, err
}

func register(ctx context.Context, form Registration, hashed string) (models.User, error) {
	count, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		return models.User{}, err
	}

	name := form.FullName()
	team := models.Team{Name: str.Squish(form.CompanyName)}
	if err := model.Create(ctx, &team); err != nil {
		return models.User{}, err
	}

	first := strings.TrimSpace(form.FirstName)
	last := strings.TrimSpace(form.LastName)
	user := models.User{
		Name:          name,
		FirstName:     &first,
		LastName:      &last,
		Email:         form.Email,
		Password:      hashed,
		CurrentTeamID: &team.ID,
		IsAdmin:       count == 0,
	}
	if err := model.Create(ctx, &user); err != nil {
		return models.User{}, err
	}
	if err := AddMembership(ctx, team.ID, user.ID, models.RoleOwner); err != nil {
		return models.User{}, err
	}

	if _, err := EnsureSeedAddresses(ctx, team.ID); err != nil {
		return models.User{}, err
	}

	return user, nil
}

// LocalPassword is the shared password for the local admin and regular user.
const LocalPassword = "password"

// LocalAccounts are the operator and the regular account used in local development.
func LocalAccounts() []LocalAccount {
	return []LocalAccount{
		{Name: "Admin User", FirstName: "Admin", LastName: "User", Email: "admin@example.com", Team: "Admin", Admin: true},
		{Name: "Regular User", FirstName: "Regular", LastName: "User", Email: "user@example.com", Team: "Regular", Admin: false},
	}
}

// LocalAccount is one local development login.
type LocalAccount struct {
	Name      string
	FirstName string
	LastName  string
	Email     string
	Team      string
	Admin     bool
}

// EnsureLocalUsers creates any missing local accounts and their trigger addresses.
func EnsureLocalUsers(ctx context.Context) error {
	for _, account := range LocalAccounts() {
		if _, err := EnsureLocalUser(ctx, account); err != nil {
			return err
		}
	}
	return nil
}

// EnsureLocalUser creates account when that email is not already registered.
// It reports whether it created the account.
func EnsureLocalUser(ctx context.Context, account LocalAccount) (bool, error) {
	exists, err := model.Query[models.User]().WhereEq("email", account.Email).Exists(ctx)
	if err != nil || exists {
		return false, err
	}

	hashed, err := hash.Make(ctx, LocalPassword)
	if err != nil {
		return false, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		admin := account.Admin
		if admin {
			taken, err := model.Query[models.User]().WhereEq("is_admin", true).Exists(ctx)
			if err != nil {
				return err
			}
			admin = !taken
		}

		team, err := factories.Team.Create(ctx, func(team *models.Team) {
			team.Name = account.Team
		})
		if err != nil {
			return err
		}
		first := account.FirstName
		last := account.LastName
		user, err := factories.User.Create(ctx, func(user *models.User) {
			user.Name = account.Name
			user.FirstName = &first
			user.LastName = &last
			user.Email = account.Email
			user.Password = hashed
			user.IsAdmin = admin
			user.CurrentTeamID = &team.ID
		})
		if err != nil {
			return err
		}
		if err := AddMembership(ctx, team.ID, user.ID, models.RoleOwner); err != nil {
			return err
		}
		_, err = EnsureSeedAddresses(ctx, team.ID)
		return err
	})
	return err == nil, err
}

// EnsureSeedAddresses creates active trigger addresses until the brand has SeedAddressCount of them.
func EnsureSeedAddresses(ctx context.Context, teamID int64) ([]models.SeedAddress, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.SeedAddress, error) {
		existing, err := model.Query[models.SeedAddress]().
			WhereEq("team_id", teamID).
			WhereEq("active", true).
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return nil, err
		}
		for len(existing) < SeedAddressCount {
			address, err := TriggerAddress(services.From(ctx).SeedTriggerDomain)
			if err != nil {
				return nil, err
			}
			seed := models.SeedAddress{TeamID: teamID, Address: address, Active: true}
			if err := model.Create(ctx, &seed); err != nil {
				return nil, err
			}
			existing = append(existing, seed)
		}
		return existing, nil
	})
}

// RotateSeedAddresses retires every active trigger address for the team and replaces each one.
func RotateSeedAddresses(ctx context.Context, teamID int64) ([]models.SeedAddress, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.SeedAddress, error) {
		current, err := model.Query[models.SeedAddress]().
			WhereEq("team_id", teamID).
			WhereEq("active", true).
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return nil, err
		}

		next := make([]models.SeedAddress, 0, len(current))
		for i := range current {
			replacement, err := RotateSeedAddress(ctx, &current[i])
			if err != nil {
				return nil, err
			}
			next = append(next, replacement)
		}
		return next, nil
	})
}

// RotateSeedAddress retires one active trigger address and issues a replacement.
func RotateSeedAddress(ctx context.Context, current *models.SeedAddress) (models.SeedAddress, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.SeedAddress, error) {
		updated, err := db.Table("seed_addresses").
			WhereEq("id", current.ID).
			WhereEq("team_id", current.TeamID).
			WhereEq("active", true).
			Update(ctx, db.Values{"active": false, "updated_at": date.Now(ctx)})
		if err != nil {
			return models.SeedAddress{}, err
		}
		if updated == 0 {
			return models.SeedAddress{}, fmt.Errorf("seed address is no longer active")
		}
		address, err := TriggerAddress(services.From(ctx).SeedTriggerDomain)
		if err != nil {
			return models.SeedAddress{}, err
		}
		next := models.SeedAddress{TeamID: current.TeamID, Address: address, Active: true}
		if err := model.Create(ctx, &next); err != nil {
			return models.SeedAddress{}, err
		}
		return next, nil
	})
}

func TriggerAddress(domain string) (string, error) {
	domain = strings.Trim(strings.ToLower(strings.TrimSpace(domain)), ".")
	if domain == "" {
		return "", fmt.Errorf("seed trigger domain is not configured")
	}
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf) + "@" + domain, nil
}
