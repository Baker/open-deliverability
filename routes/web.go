package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/blocklists"
	"app/handlers/dashboard"
	"app/handlers/groupdomains"
	"app/handlers/groupips"
	"app/handlers/groups"
	"app/handlers/monitoreddomainchecks"
	"app/handlers/monitoreddomainimportdismissals"
	"app/handlers/monitoreddomainimportlines"
	"app/handlers/monitoreddomainimports"
	"app/handlers/monitoreddomains"
	"app/handlers/monitoredipchecks"
	"app/handlers/monitoredipimportdismissals"
	"app/handlers/monitoredipimportlines"
	"app/handlers/monitoredipimports"
	"app/handlers/monitoredips"
	"app/handlers/monitorimports"
	"app/handlers/registrations"
	"app/handlers/seedaddresses"
	"app/handlers/seedaddressrotations"
	"app/handlers/seedinboxes"
	"app/handlers/seedinboxtests"
	"app/handlers/seedlistexports"
	"app/handlers/seedlists"
	"app/handlers/seedtests"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/welcome"
	"app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	guests := route.Middleware(auth.RedirectIfAuthenticated{})
	guests.Get("/login", sessions.Create).Name("login")
	guests.Post("/login", sessions.Store)
	guests.Get("/register", registrations.Create).Name("register")
	guests.Post("/register", registrations.Store)

	signedIn := route.Middleware(auth.Authenticate{})
	signedIn.Post("/logout", sessions.Destroy).Name("logout")
	signedIn.Get("/dashboard", dashboard.Show).Name("dashboard")

	signedIn.Get("/groups", groups.Index).Name("groups.index")
	signedIn.Post("/groups", groups.Store).Name("groups.store")
	signedIn.Get("/groups/{group}", groups.Show).Name("groups.show")
	signedIn.Post("/groups/{group}", groups.Update).Name("groups.update")
	signedIn.Delete("/groups/{group}", groups.Destroy).Name("groups.destroy")
	signedIn.Post("/groups/{group}/ips", groupips.Store).Name("group-ips.store")
	signedIn.Delete("/groups/{group}/ips/{monitored_ip}", groupips.Destroy).Name("group-ips.destroy")
	signedIn.Post("/groups/{group}/domains", groupdomains.Store).Name("group-domains.store")
	signedIn.Delete("/groups/{group}/domains/{monitored_domain}", groupdomains.Destroy).Name("group-domains.destroy")
	signedIn.Get("/imports", monitorimports.Index).Name("imports.index")

	signedIn.Get("/monitored-ips", monitoredips.Index).Name("monitored-ips.index")
	signedIn.Post("/monitored-ips", monitoredips.Store).Name("monitored-ips.store")
	signedIn.Get("/monitored-ips/import", monitoredipimports.Create).Name("monitored-ips.import")
	signedIn.Post("/monitored-ips/import", monitoredipimports.Store).Name("monitored-ips.import.store")
	signedIn.Get("/monitored-ips/imports/{monitor_import}", monitoredipimports.Show).Where("monitor_import", routing.Number).Name("monitored-ips.imports.show")
	signedIn.Post("/monitored-ips/imports/{monitor_import}/run", monitoredipimports.Update).Where("monitor_import", routing.Number).Name("monitored-ips.imports.update")
	signedIn.Post("/monitored-ips/imports/{monitor_import}/lines/{line}", monitoredipimportlines.Update).Where("monitor_import", routing.Number).Where("line", routing.Number).Name("monitored-ips.imports.lines.update")
	signedIn.Delete("/monitored-ips/imports/{monitor_import}/lines/{line}", monitoredipimportlines.Destroy).Where("monitor_import", routing.Number).Where("line", routing.Number).Name("monitored-ips.imports.lines.destroy")
	signedIn.Post("/monitored-ips/imports/{monitor_import}/dismissal", monitoredipimportdismissals.Store).Where("monitor_import", routing.Number).Name("monitored-ips.imports.dismissal")
	signedIn.Get("/monitored-ips/{monitored_ip}", monitoredips.Show).Where("monitored_ip", routing.Number).Name("monitored-ips.show")
	signedIn.Post("/monitored-ips/{monitored_ip}", monitoredips.Update).Where("monitored_ip", routing.Number).Name("monitored-ips.update")
	signedIn.Delete("/monitored-ips/{monitored_ip}", monitoredips.Destroy).Where("monitored_ip", routing.Number).Name("monitored-ips.destroy")
	signedIn.Post("/monitored-ips/{monitored_ip}/checks", monitoredipchecks.Store).Where("monitored_ip", routing.Number).Name("monitored-ip-checks.store")

	signedIn.Get("/monitored-domains", monitoreddomains.Index).Name("monitored-domains.index")
	signedIn.Post("/monitored-domains", monitoreddomains.Store).Name("monitored-domains.store")
	signedIn.Get("/monitored-domains/import", monitoreddomainimports.Create).Name("monitored-domains.import")
	signedIn.Post("/monitored-domains/import", monitoreddomainimports.Store).Name("monitored-domains.import.store")
	signedIn.Get("/monitored-domains/imports/{monitor_import}", monitoreddomainimports.Show).Where("monitor_import", routing.Number).Name("monitored-domains.imports.show")
	signedIn.Post("/monitored-domains/imports/{monitor_import}/run", monitoreddomainimports.Update).Where("monitor_import", routing.Number).Name("monitored-domains.imports.update")
	signedIn.Post("/monitored-domains/imports/{monitor_import}/lines/{line}", monitoreddomainimportlines.Update).Where("monitor_import", routing.Number).Where("line", routing.Number).Name("monitored-domains.imports.lines.update")
	signedIn.Delete("/monitored-domains/imports/{monitor_import}/lines/{line}", monitoreddomainimportlines.Destroy).Where("monitor_import", routing.Number).Where("line", routing.Number).Name("monitored-domains.imports.lines.destroy")
	signedIn.Post("/monitored-domains/imports/{monitor_import}/dismissal", monitoreddomainimportdismissals.Store).Where("monitor_import", routing.Number).Name("monitored-domains.imports.dismissal")
	signedIn.Get("/monitored-domains/{monitored_domain}", monitoreddomains.Show).Where("monitored_domain", routing.Number).Name("monitored-domains.show")
	signedIn.Post("/monitored-domains/{monitored_domain}", monitoreddomains.Update).Where("monitored_domain", routing.Number).Name("monitored-domains.update")
	signedIn.Delete("/monitored-domains/{monitored_domain}", monitoreddomains.Destroy).Where("monitored_domain", routing.Number).Name("monitored-domains.destroy")
	signedIn.Post("/monitored-domains/{monitored_domain}/checks", monitoreddomainchecks.Store).Where("monitored_domain", routing.Number).Name("monitored-domain-checks.store")

	signedIn.Get("/seed-list", seedlists.Show).Name("seed-list.show")
	signedIn.Get("/seed-list.csv", seedlistexports.Show).Name("seed-list.csv")
	signedIn.Post("/seed-addresses/{seed_address}/rotations", seedaddresses.Store).Name("seed-addresses.rotate")
	signedIn.Post("/seed-address-rotations", seedaddressrotations.Store).Name("seed-address-rotations.store")
	signedIn.Get("/seed-tests", seedtests.Index).Name("seed-tests.index")
	signedIn.Get("/seed-tests/{seed_test}", seedtests.Show).Name("seed-tests.show")

	signedIn.Get("/settings", settings.Show).Name("settings.show")
	signedIn.Post("/settings", settings.Update).Name("settings.update")

	admin := signedIn.Prefix("/admin").Middleware(middleware.Admin{})
	admin.Get("/blocklists", blocklists.Index).Name("blocklists.index")
	admin.Post("/blocklists", blocklists.Store).Name("blocklists.store")
	admin.Post("/blocklists/{blocklist}/edit", blocklists.Edit).Name("blocklists.edit")
	admin.Post("/blocklists/{blocklist}", blocklists.Update).Name("blocklists.update")
	admin.Delete("/blocklists/{blocklist}", blocklists.Destroy).Name("blocklists.destroy")
	admin.Get("/seed-inboxes", seedinboxes.Index).Name("seed-inboxes.index")
	admin.Post("/seed-inboxes", seedinboxes.Store).Name("seed-inboxes.store")
	admin.Delete("/seed-inboxes/{seed_inbox}", seedinboxes.Destroy).Name("seed-inboxes.destroy")
	admin.Post("/seed-inboxes/{seed_inbox}/tests", seedinboxtests.Store).Name("seed-inbox-tests.store")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
