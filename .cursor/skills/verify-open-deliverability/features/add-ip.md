# Add an IP address

Add an IP address lets a signed-in person put a sending address on the current team's list, see it again on its own page, and remove it. A value that is not an IP stays off the list.

## Sub-features

- `ip-empty` shows the empty list.
- `ip-save` stores a label and address and shows them on the list and the monitor page.
- `ip-reject` leaves an invalid address off the list.
- `ip-remove` deletes a saved address after a confirmation.

## How to get to it (user POV)

- Choose `IP addresses` in the sidebar, under `Monitors`.
- Choose `IP addresses` on the dashboard, beside `Recent checks`.
- Open a saved IP, then choose the `IP addresses` link above the heading.
- On a group with no IP addresses to add, choose the `Monitors` link.
- Open `/monitored-ips`.
- On the IP import page, choose `IP addresses`.
- On an IP import review, choose `IP addresses`. After that import finishes, choose `Back to IP addresses`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- No monitored IP exists yet. A fresh launch is that state.
- `doctor` reports the expected URL and isolated database.

- **Sign in.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Open the list.** Choose `IP addresses` in the sidebar. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "IP addresses" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "IP addresses"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No IP addresses yet."`.
- **Enter the address.** Type the label and address. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Label" --value "Edge"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Address" --value "203.0.113.10"`.
- **Save.** Choose `Add IP`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add IP"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "IP added."`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "203.0.113.10"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Edge"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "unknown"`.
- **Open the monitor.** Choose that address. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "203.0.113.10"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "203.0.113.10"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Edge"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Blocklist results for this sending IP."`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "unknown"`.
- **Confirm the row.** Read it back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select address, label, last_status from monitored_ips where team_id = (select current_team_id from users where email = 'user@example.com')" --expect "203.0.113.10	edge	unknown"`.
- **Reject a bad value.** Return to the list and submit `not-an-ip`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Address" --value "not-an-ip"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add IP"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "The address field must be a valid IP address."` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser missing --role link --name "not-an-ip"`.
- **Proof.** Return to the saved list and capture it before removing the address. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/add-ip/list.aria.txt`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/add-ip/list.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "203.0.113.10"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Edge"`.
- **Remove.** Open the saved monitor, choose `Remove`, and confirm in the dialog. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips/1`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Remove"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Remove" --within-role dialog --within-name "Remove 203.0.113.10?"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No IP addresses yet."`.

## Gotchas

- The stored label is lowercased. The page shows it with the first letter capitalized. Assert `Edge` on screen and `edge` in the database.
- `203.0.113.10` is the documentation address this recipe uses. `unknown` means no blocklist check has run. Check now belongs to the listing-history recipe, which uses the verification DNS stub.
- The first saved address is `/monitored-ips/1` only on a fresh database. If the remove step cannot open that URL, the database was not at the baseline.
- The monitor's `Remove` control and the dialog's `Remove` control share a name. Confirm with `--within-role dialog`.
- This recipe opens the list from the sidebar. The dashboard link, the monitor breadcrumb, the group `Monitors` link, the import pages, and `/monitored-ips` are other ways in.
- After a rejected submit, the Address field's accessible name includes the error. Open `/monitored-ips` again before filling `Address`.
- `Monitors` starts expanded. If `IP addresses` is not visible, choose the `Monitors` button before the link.
- A fresh launch has no IP import, so this list has no import banner. The banner and `Dismiss` belong to the import IP addresses recipe.
- The toast reads `IP added.` The list link and the database row are the proof that it was saved.
