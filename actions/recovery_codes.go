package actions

import (
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func RevealRecoveryCodes(r *web.Request) error {
	user := models.CurrentUser(r)
	now := date.Now(r)
	if err := model.Update(r, user, db.Values{"recovery_codes_generated_at": now}); err != nil {
		return err
	}
	r.Session().Flash("reveal_recovery_codes", true)
	return nil
}

func ForgetRecoveryCodesGeneratedAt(r *web.Request) error {
	return model.Update(r, models.CurrentUser(r), db.Values{"recovery_codes_generated_at": nil})
}

func RecoveryCodesFilename(r *web.Request, user *models.User, at time.Time) string {
	website := strings.ToLower(strings.Join(strings.Fields(config.From(r).App.Name), "-"))
	return website + "-" + user.Email + "-" + at.UTC().Format(time.DateOnly) + ".txt"
}
