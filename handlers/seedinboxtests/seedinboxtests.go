package seedinboxtests

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/mailboxes"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSeedInboxes()); err != nil {
		return web.Fail(err)
	}
	inbox, err := model.FromRoute[models.SeedInbox](r, "seed_inbox")
	if err != nil {
		return web.Fail(err)
	}

	err = services.From(r).Mailboxes.Ping(r, mailboxes.Account{
		Host:       inbox.Host,
		Port:       inbox.Port,
		Encryption: inbox.Encryption,
		Username:   inbox.Username,
		Password:   inbox.Password.Value,
		Folders:    inbox.Folders.V,
	})
	if err != nil {
		return web.Invalid("connection", "Could not sign in to that mailbox.")
	}
	inertia.Flash(r, "toast", "Connection succeeded.")
	return web.RedirectRoute("seed-inboxes.index")
}
