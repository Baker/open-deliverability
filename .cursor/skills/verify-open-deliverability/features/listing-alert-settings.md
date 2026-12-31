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

- **Open settings.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /settings`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Listing alerts"`.
- **Turn alerts off.** Uncheck “Email listing and delist alerts”, submit **Save**, and run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db query "SELECT listing_alert_emails FROM teams LIMIT 1"` expecting `0`.
- **Turn alerts on.** Check the box again, save, and query expecting `1`.

## Gotchas

- Members who are not owner/admin can read the page but cannot change the toggle.
- The verification database must include migration `000026` so `listing_alert_emails` exists.