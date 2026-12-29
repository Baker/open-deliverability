package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"

	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

func TestBackfillRecoveryCodesGeneratedAtUsesEnabledAt(t *testing.T) {
	client := tests.New(t)
	credentials, err := auth.GenerateTwoFactorCredentials(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	enabled := client.Create(factories.User, func(user *models.User) {
		user.TwoFactor = new(crypt.NewEncrypted(credentials))
		user.RecoveryCodesGeneratedAt = nil
	})
	plain := client.Create(factories.User)

	if err := migrations.BackfillRecoveryCodesGeneratedAt(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.Refresh(&enabled)
	if enabled.RecoveryCodesGeneratedAt == nil {
		t.Fatal("expected recovery codes generated at to be backfilled")
	}
	got := enabled.RecoveryCodesGeneratedAt.UTC().Truncate(time.Microsecond)
	want := credentials.EnabledAt().UTC().Truncate(time.Microsecond)
	if !got.Equal(want) {
		t.Fatalf("generated at = %v, want %v", got, want)
	}

	client.Refresh(&plain)
	if plain.RecoveryCodesGeneratedAt != nil {
		t.Fatal("expected an account without two-factor to stay unset")
	}
}
