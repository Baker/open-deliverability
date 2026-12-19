package seedinboxes

import (
	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mailboxes"
	"app/models"
)

type StoreInbox struct {
	Provider   string `json:"provider"`
	Address    string `json:"address" transform:"lowercase"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Encryption string `json:"encryption"`
	Username   string `json:"username"`
	Password   string `json:"password"`
}

func (f *StoreInbox) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Provider, rule.Required, rule.In("gmail", "outlook", "imap")),
		rule.Field(&f.Address, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Host, rule.Max(255)),
		rule.Field(&f.Port, rule.Between(0, 65535)),
		rule.Field(&f.Encryption, rule.Required, rule.In("tls", "starttls", "none")),
		rule.Field(&f.Username, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Max(1000)),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSeedInboxes()); err != nil {
		return web.Fail(err)
	}
	inboxes, err := model.Query[models.SeedInbox]().WhereEq("active", true).OrderBy("address").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/SeedInboxes", inertia.Props{"inboxes": inboxes})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSeedInboxes()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreInbox]()
	if err != nil {
		return web.Fail(err)
	}

	host, port := form.Host, form.Port
	if host == "" {
		switch form.Provider {
		case "gmail":
			host = "imap.gmail.com"
		case "outlook":
			host = "outlook.office365.com"
		default:
			return web.Invalid("host", "The host field is required.")
		}
	}
	if port == 0 {
		port = 993
	}

	inbox := models.SeedInbox{
		Provider:   form.Provider,
		Address:    form.Address,
		Host:       host,
		Port:       port,
		Encryption: form.Encryption,
		Username:   form.Username,
		Password:   crypt.NewEncrypted(form.Password),
		Folders:    db.NewJSON(mailboxes.DefaultFolders(form.Provider)),
		Active:     true,
	}
	if err := model.Create(r, &inbox); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Seed inbox added.")
	return web.RedirectRoute("seed-inboxes.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSeedInboxes()); err != nil {
		return web.Fail(err)
	}
	inbox, err := model.FromRoute[models.SeedInbox](r, "seed_inbox")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &inbox, db.Values{"active": false}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Seed inbox removed.")
	return web.RedirectRoute("seed-inboxes.index")
}
