package migrations

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

func databaseAuditHardening(ctx context.Context) error {
	if err := schema.Alter(ctx, "monitor_imports", func(table *schema.Blueprint) {
		table.Timestamp("claimed_at").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "blocklist_checks", func(table *schema.Blueprint) {
		table.Index("blocklist_id")
		table.Index("target_type", "target_id", "checked_at")
		table.Index("checked_at")
		table.Check("blocklist_checks_status_check", "status in ('listed', 'clean', 'error')")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "seed_tests", func(table *schema.Blueprint) {
		table.Index("seed_address_id")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "group_monitored_ip", func(table *schema.Blueprint) {
		table.Index("monitored_ip_id")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "group_monitored_domain", func(table *schema.Blueprint) {
		table.Index("monitored_domain_id")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "team_memberships", func(table *schema.Blueprint) {
		table.Index("user_id")
		table.Check("team_memberships_role_check", "role in ('owner', 'admin', 'member')")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "monitor_imports", func(table *schema.Blueprint) {
		table.Check("monitor_imports_status_check", "status in ('draft', 'queued', 'running', 'completed', 'failed')")
	}); err != nil {
		return err
	}

	if err := addSetNullForeignKeys(ctx); err != nil {
		return err
	}

	return hashExistingInvitationTokens(ctx)
}

func addSetNullForeignKeys(ctx context.Context) error {
	if err := schema.Alter(ctx, "monitor_import_rows", func(table *schema.Blueprint) {
		table.Foreign("group_id").References("groups", "id").NullOnDelete()
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Foreign("dismissed_ip_import_id").References("monitor_imports", "id").NullOnDelete()
		table.Foreign("dismissed_domain_import_id").References("monitor_imports", "id").NullOnDelete()
	})
}

func hashExistingInvitationTokens(ctx context.Context) error {
	invites, err := model.Query[models.TeamInvitation]().Get(ctx)
	if err != nil {
		return err
	}
	for _, invite := range invites {
		if len(invite.Token) == 64 {
			continue
		}
		sum := sha256.Sum256([]byte(invite.Token))
		hash := hex.EncodeToString(sum[:])
		if _, err := db.Table("team_invitations").WhereEq("id", invite.ID).Update(ctx, db.Values{
			"token": hash,
		}); err != nil {
			return err
		}
	}
	return nil
}
