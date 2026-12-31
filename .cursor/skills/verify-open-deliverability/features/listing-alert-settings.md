# Listing alert settings

Signed-in owners and admins open **Settings** from the sidebar, see the listing alert toggle, save it off or on, and the team’s `listing_alert_emails` column updates.

## Sub-features

- `settings-nav` — Settings link appears in the signed-in navigation.
- `settings-toggle-off` — Owner turns off listing alert emails and the setting persists.
- `settings-toggle-on` — Owner turns listing alert emails back on.

## How to get to it (user POV)

- Sidebar → **Settings** (`/settings`).

## Driving it with control-open-deliverability

Preconditions: launch the isolated server and sign in as `user@example.com` (team owner).

- **Sign in.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Open settings.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Settings" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Settings"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Listing alerts"`.
- **Turn alerts off.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role checkbox --name "Email listing and delist alerts Turn this off when you do not want digest emails for new blocklist events."`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Save"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Settings saved."`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select listing_alert_emails from teams where id = (select current_team_id from users where email = 'user@example.com')" --expect "0"`.
- **Turn alerts on.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role checkbox --name "Email listing and delist alerts Turn this off when you do not want digest emails for new blocklist events."`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Save"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Settings saved."`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select listing_alert_emails from teams where id = (select current_team_id from users where email = 'user@example.com')" --expect "1"`.

## Gotchas

- Members who are not owner/admin can read the page but cannot change the toggle.
- The isolated database must run migrations through `000027` so `listing_alert_emails` exists (`000026` adds `listing_events.source` on the stacked M1 branch).