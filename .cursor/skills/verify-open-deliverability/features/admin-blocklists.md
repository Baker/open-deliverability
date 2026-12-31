# Admin blocklists

Admin blocklists lets an operator save a private query zone and see only a masked label. A regular user cannot open the page.

## Sub-features

- `blocklists-refuse` keeps a regular user off the page.
- `blocklists-admin` opens the catalog for `admin@example.com`.
- `blocklists-mask` stores a query zone and shows `●●●●` in place of the private label.
- `blocklists-zone-health` shows whether each enabled list answered its configured test target, plus plain-language unhealthy guidance.

## How to get to it (user POV)

- Sign in as `admin@example.com` and choose `Blocklists` in the sidebar.
- Open `/admin/blocklists`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- A fresh launch is the baseline. PSBL has no query zone yet.
- `doctor` reports the expected URL and isolated database.

- **Regular user refused.** Sign in as `user@example.com` and open `/admin/blocklists`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /admin/blocklists --expect-status 403`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "403"`.
- **Admin sign in.** Log out, then sign in as the operator. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /dashboard`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log out"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Log in"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "admin@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "Blocklists"`.
- **Open the catalog.** Choose `Blocklists` in the sidebar. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Blocklists" --within-role navigation` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Blocklists"`.
- **Save a query zone.** Filter to PSBL, open Edit, and save `paid.psbl.surriel.com`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role searchbox --name "Filter lists" --value "PSBL"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Edit"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Edit PSBL?"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Query zone" --value "paid.psbl.surriel.com"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Save" --within-role dialog --within-name "Edit PSBL?"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "●●●●.psbl.surriel.com"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser missing --text "paid.psbl.surriel.com"`.
- **Confirm the row.** Read it back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select zone, query_zone is not null from blocklists where zone = 'psbl.surriel.com' and kind = 'ipv4'" --expect "psbl.surriel.com	1"`.
- **Zone health copy.** Launch already ran `blocklists:zone-health-demo`. Confirm seeded status in the database, then read unhealthy guidance in the UI. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select zone_health_status from blocklists where zone = 'zen.spamhaus.org' and kind = 'ipv4'" --expect "healthy"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select zone_health_status from blocklists where zone = 'zen.spamhaus.org' and kind = 'ipv6'" --expect "healthy"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select zone_health_reason from blocklists where zone = 'bl.spamcop.net' and kind = 'ipv4'" --expect "clean"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select zone_health_reason from blocklists where zone = 'dnsbl.dronebl.org' and kind = 'ipv4'" --expect "wildcard"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role searchbox --name "Filter lists" --value "SpamCop"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "This list’s monitor results show list trouble, not a clean IP or domain. Check the API key or query access, try another resolver, or turn the list off until the operator fixes the zone."`. Filter to `DroneBL`, read the row, and see `answers listed for everything` with guidance that the zone lists every probe.
- **Proof.** Capture the catalog. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role searchbox --name "Filter lists" --value "PSBL"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/admin-blocklists/list.aria.txt`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/admin-blocklists/list.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Blocklists"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "●●●●.psbl.surriel.com"`.

## Gotchas

- Every Edit button is named `Edit`. Filter to `PSBL` before clicking Edit.
- The query zone field is a password input. Fill it with `--label "Query zone"`.
- The stored query zone is encrypted. Assert that `query_zone` is not null, and that the page shows the mask rather than `paid.psbl.surriel.com`.
- Wait for the `Dashboard` heading after `Log in`. A click that returns before the session exists sends the next visit to `/login`.
- After the 403 page there is no sidebar. Open `/dashboard` before `Log out`.
- Admin seed inboxes stay off this map. Adding an inbox needs a real mailbox this harness does not have.
