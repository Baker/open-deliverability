package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	laravelmiddleware "go.laravel.com/middleware"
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
	"app/handlers/passwordconfirmations"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/registrations"
	"app/handlers/seedaddresses"
	"app/handlers/seedaddressrotations"
	"app/handlers/seedinboxes"
	"app/handlers/seedinboxtests"
	"app/handlers/seedlistexports"
	"app/handlers/seedlists"
	"app/handlers/seedtests"
	"app/handlers/sessions"
	"app/handlers/teaminvitationaccepts"
	"app/handlers/teaminvitations"
	"app/handlers/teammembers"
	"app/handlers/teammemberships"
	"app/handlers/teams"
	"app/handlers/teamswitches"
	"app/handlers/twofactor"
	"app/handlers/twofactorchallenges"
	"app/handlers/twofactorconfirmations"
	"app/handlers/twofactorrecoverycodes"
	"app/handlers/userprofiles"
	"app/handlers/usersecurity"
	"app/handlers/usersettings"
	"app/handlers/userteams"
	"app/handlers/verification"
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
	guests.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
	guests.Post("/forgot-password", passwordresetlinks.Store).
		Middleware(laravelmiddleware.ThrottlePerMinute(6).WithBucket("password-reset-link"))
	guests.Get("/reset-password/{token}", passwordresets.Show).Name("password.reset")
	guests.Post("/reset-password", passwordresets.Store).
		Middleware(laravelmiddleware.ThrottlePerMinute(6).WithBucket("password-reset"))
	guests.Get("/two-factor-challenge", twofactorchallenges.Create).Name("two-factor.challenge")
	guests.Post("/two-factor-challenge", twofactorchallenges.Store)

	signedIn := route.Middleware(auth.Authenticate{}, middleware.CurrentTeam{})
	signedIn.Post("/logout", sessions.Destroy).Name("logout")
	signedIn.Get("/confirm-password", passwordconfirmations.Create).Name("password.confirm")
	signedIn.Post("/confirm-password", passwordconfirmations.Store).Middleware(laravelmiddleware.ThrottlePerMinute(5))
	signedIn.Get("/user/settings", usersettings.Show).Name("user.settings")
	signedIn.Post("/user/profile", userprofiles.Update).Name("user.profile")
	signedIn.Post("/user/email", usersettings.Update).Name("user.email")
	signedIn.Get("/email/verify", verification.Notice).Name("verification.notice")
	signedIn.Post("/email/verification-notification", verification.Resend).
		Middleware(laravelmiddleware.ThrottlePerMinute(6).WithBucket("verification-resend")).
		Name("verification.send")
	signedIn.Get("/email/verify/{id}/{hash}", verification.Verify).
		Middleware(laravelmiddleware.ThrottlePerMinute(6).WithBucket("verification-verify")).
		Name("verification.verify")

	verified := signedIn.Middleware(auth.RequireVerifiedEmail{})
	verified.Get("/dashboard", dashboard.Show).Name("dashboard")
	verified.Get("/team", teams.Show).Name("team.show")
	verified.Post("/team", teams.Update).Name("team.update")
	verified.Post("/teams", teams.Store).Name("teams.store")
	verified.Post("/teams/{team}/switch", teamswitches.Store).Name("teams.switch")
	verified.Get("/team/members", teammembers.Index).Name("team-members.index")
	verified.Post("/team/invitations", teaminvitations.Store).Name("team-invitations.store")
	verified.Delete("/team/invitations/{team_invitation}", teaminvitations.Destroy).Where("team_invitation", routing.Number).Name("team-invitations.destroy")
	verified.Post("/team/members/{user}", teammembers.Update).Where("user", routing.Number).Name("team-members.update")
	verified.Delete("/team/members/{user}", teammembers.Destroy).Where("user", routing.Number).Name("team-members.destroy")
	verified.Delete("/team/membership", teammemberships.Destroy).Name("team-membership.destroy")
	verified.Get("/team-invitations/{token}", teaminvitationaccepts.Show).Name("team-invitations.show")
	verified.Post("/team-invitations/{token}", teaminvitationaccepts.Store).Name("team-invitations.accept")
	verified.Get("/user/invitations/{team_invitation}", teaminvitationaccepts.ShowForUser).Where("team_invitation", routing.Number).Name("user-invitations.show")
	verified.Post("/user/invitations/{team_invitation}", teaminvitationaccepts.StoreForUser).Where("team_invitation", routing.Number).Name("user-invitations.accept")
	verified.Get("/user/teams", userteams.Index).Name("user.teams")
	verified.Delete("/user/teams/{team}", userteams.Destroy).Where("team", routing.Number).Name("user.teams.leave")

	security := verified.Middleware(auth.RequirePassword{})
	security.Get("/user/security", usersecurity.Show).Name("user.security")
	security.Post("/user/password", usersecurity.Update).Name("user.password")
	security.Post("/user/security/two-factor", twofactor.Store).Name("two-factor.store")
	security.Post("/user/security/two-factor/confirm", twofactorconfirmations.Store).Name("two-factor.confirm")
	security.Post("/user/security/two-factor/recovery-codes", twofactorrecoverycodes.Store).Name("two-factor.recovery-codes")
	security.Delete("/user/security/two-factor", twofactor.Destroy).Name("two-factor.destroy")
	security.Get("/settings/two-factor", func(r *web.Request) *web.Response {
		return web.RedirectRoute("user.security")
	})

	verified.Get("/groups", groups.Index).Name("groups.index")
	verified.Post("/groups", groups.Store).Name("groups.store")
	verified.Get("/groups/{group}", groups.Show).Name("groups.show")
	verified.Post("/groups/{group}", groups.Update).Name("groups.update")
	verified.Delete("/groups/{group}", groups.Destroy).Name("groups.destroy")
	verified.Post("/groups/{group}/ips", groupips.Store).Name("group-ips.store")
	verified.Delete("/groups/{group}/ips/{monitored_ip}", groupips.Destroy).Name("group-ips.destroy")
	verified.Post("/groups/{group}/domains", groupdomains.Store).Name("group-domains.store")
	verified.Delete("/groups/{group}/domains/{monitored_domain}", groupdomains.Destroy).Name("group-domains.destroy")
	verified.Get("/imports", monitorimports.Index).Name("imports.index")

	verified.Get("/monitored-ips", monitoredips.Index).Name("monitored-ips.index")
	verified.Post("/monitored-ips", monitoredips.Store).Name("monitored-ips.store")
	verified.Get("/monitored-ips/import", monitoredipimports.Create).Name("monitored-ips.import")
	verified.Post("/monitored-ips/import", monitoredipimports.Store).Name("monitored-ips.import.store")
	verified.Get("/monitored-ips/imports/{monitor_import}", monitoredipimports.Show).Where("monitor_import", routing.Number).Name("monitored-ips.imports.show")
	verified.Post("/monitored-ips/imports/{monitor_import}/run", monitoredipimports.Update).Where("monitor_import", routing.Number).Name("monitored-ips.imports.update")
	verified.Post("/monitored-ips/imports/{monitor_import}/lines/{line}", monitoredipimportlines.Update).Where("monitor_import", routing.Number).Where("line", routing.Number).Name("monitored-ips.imports.lines.update")
	verified.Delete("/monitored-ips/imports/{monitor_import}/lines/{line}", monitoredipimportlines.Destroy).Where("monitor_import", routing.Number).Where("line", routing.Number).Name("monitored-ips.imports.lines.destroy")
	verified.Post("/monitored-ips/imports/{monitor_import}/dismissal", monitoredipimportdismissals.Store).Where("monitor_import", routing.Number).Name("monitored-ips.imports.dismissal")
	verified.Get("/monitored-ips/{monitored_ip}", monitoredips.Show).Where("monitored_ip", routing.Number).Name("monitored-ips.show")
	verified.Post("/monitored-ips/{monitored_ip}", monitoredips.Update).Where("monitored_ip", routing.Number).Name("monitored-ips.update")
	verified.Delete("/monitored-ips/{monitored_ip}", monitoredips.Destroy).Where("monitored_ip", routing.Number).Name("monitored-ips.destroy")
	verified.Post("/monitored-ips/{monitored_ip}/checks", monitoredipchecks.Store).Where("monitored_ip", routing.Number).Name("monitored-ip-checks.store")

	verified.Get("/monitored-domains", monitoreddomains.Index).Name("monitored-domains.index")
	verified.Post("/monitored-domains", monitoreddomains.Store).Name("monitored-domains.store")
	verified.Get("/monitored-domains/import", monitoreddomainimports.Create).Name("monitored-domains.import")
	verified.Post("/monitored-domains/import", monitoreddomainimports.Store).Name("monitored-domains.import.store")
	verified.Get("/monitored-domains/imports/{monitor_import}", monitoreddomainimports.Show).Where("monitor_import", routing.Number).Name("monitored-domains.imports.show")
	verified.Post("/monitored-domains/imports/{monitor_import}/run", monitoreddomainimports.Update).Where("monitor_import", routing.Number).Name("monitored-domains.imports.update")
	verified.Post("/monitored-domains/imports/{monitor_import}/lines/{line}", monitoreddomainimportlines.Update).Where("monitor_import", routing.Number).Where("line", routing.Number).Name("monitored-domains.imports.lines.update")
	verified.Delete("/monitored-domains/imports/{monitor_import}/lines/{line}", monitoreddomainimportlines.Destroy).Where("monitor_import", routing.Number).Where("line", routing.Number).Name("monitored-domains.imports.lines.destroy")
	verified.Post("/monitored-domains/imports/{monitor_import}/dismissal", monitoreddomainimportdismissals.Store).Where("monitor_import", routing.Number).Name("monitored-domains.imports.dismissal")
	verified.Get("/monitored-domains/{monitored_domain}", monitoreddomains.Show).Where("monitored_domain", routing.Number).Name("monitored-domains.show")
	verified.Post("/monitored-domains/{monitored_domain}", monitoreddomains.Update).Where("monitored_domain", routing.Number).Name("monitored-domains.update")
	verified.Delete("/monitored-domains/{monitored_domain}", monitoreddomains.Destroy).Where("monitored_domain", routing.Number).Name("monitored-domains.destroy")
	verified.Post("/monitored-domains/{monitored_domain}/checks", monitoreddomainchecks.Store).Where("monitored_domain", routing.Number).Name("monitored-domain-checks.store")

	verified.Get("/seed-list", seedlists.Show).Name("seed-list.show")
	verified.Get("/seed-list.csv", seedlistexports.Show).Name("seed-list.csv")
	verified.Post("/seed-addresses/{seed_address}/rotations", seedaddresses.Store).Name("seed-addresses.rotate")
	verified.Post("/seed-address-rotations", seedaddressrotations.Store).Name("seed-address-rotations.store")
	verified.Get("/seed-tests", seedtests.Index).Name("seed-tests.index")
	verified.Get("/seed-tests/{seed_test}", seedtests.Show).Name("seed-tests.show")

	admin := verified.Prefix("/admin").Middleware(middleware.Admin{})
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
