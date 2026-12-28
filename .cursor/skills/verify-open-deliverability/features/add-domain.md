# Add a domain

Add a domain lets a signed-in person put a sending domain on the current team's list, see it on its own page, and remove it. A value that is not a domain name stays off the list.

## Sub-features

- `domain-empty` shows the empty list.
- `domain-save` stores a label and domain and shows them on the list and the monitor page.
- `domain-reject` leaves an invalid name off the list.
- `domain-remove` deletes a saved domain after a confirmation.

## How to get to it (user POV)

- Choose `Domains` in the sidebar, under `Monitors`.
- Choose `Domains` on the dashboard, beside `Recent checks`.
- Open a saved domain, then choose the `Domains` link above the heading.
- On a group with no domains to add, choose the `Monitors` link.
- Open `/monitored-domains`.
- On the domain import page, choose `Domains`.
- On a domain import review, choose `domains`. After that import finishes, choose `Back to domains`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- No monitored domain exists yet. A fresh launch is that state.
- `doctor` reports the expected URL and isolated database.

- **Sign in.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Open the list.** Choose `Domains` in the sidebar. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Domains" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Domains"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No domains yet."`.
- **Enter the domain.** Type the label and domain. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Label" --value "News"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Domain" --value "news.example"`.
- **Save.** Choose `Add domain`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add domain"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Domain added."`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "news.example"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "News"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "unknown"`.
- **Open the monitor.** Choose that domain. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "news.example"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "news.example"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "News"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Blocklist results for this sending domain."`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "unknown"`.
- **Confirm the row.** Read it back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select domain, label, last_status from monitored_domains where team_id = (select current_team_id from users where email = 'user@example.com')" --expect "news.example	news	unknown"`.
- **Reject a bad value.** Return to the list and submit `not a domain`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-domains`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Domain" --value "not a domain"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add domain"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "The domain must be a domain name."` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser missing --role link --name "not a domain"`.
- **Proof.** Capture the saved list. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-domains`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/add-domain/list.aria.txt`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/add-domain/list.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "news.example"`.
- **Remove.** Open the saved monitor, choose `Remove`, and confirm in the dialog. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-domains/1`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Remove"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Remove" --within-role dialog --within-name "Remove news.example?"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No domains yet."`.

## Gotchas

- The stored domain and label are lowercased. The page shows the label with the first letter capitalized. Assert `news.example` and `News` on screen, and `news` in the database.
- This recipe opens the list from the sidebar. The dashboard link, the monitor breadcrumb, the group `Monitors` link, the import pages, and `/monitored-domains` are other ways in.
- `Monitors` starts expanded. If `Domains` is not visible, choose the `Monitors` button before the link.
- After a rejected submit, the Domain field's accessible name includes the error. Open `/monitored-domains` again before filling `Domain`.
- `unknown` means no blocklist check has run. Check now belongs to the listing-history recipe, which uses the verification DNS stub.
- The toast reads `Domain added.` Assert it immediately after save. The list link and the database row are the proof that it was saved.
- The first saved domain is `/monitored-domains/1` only on a fresh database. If the remove step cannot open that URL, the database was not at the baseline.
- The monitor's `Remove` control and the dialog's `Remove` control share a name. Confirm with `--within-role dialog`.
- A fresh launch has no domain import, so this list has no import banner. The banner and `Dismiss` belong to the import domains recipe.
