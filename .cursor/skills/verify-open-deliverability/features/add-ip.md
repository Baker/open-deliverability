# Add an IP address

Add an IP address lets a signed-in person put a sending address on their list, see it again on its own page, and remove it. A value that is not an IP stays off the list.

## Sub-features

- `ip-empty` shows the empty list.
- `ip-save` stores a label and address and shows them on the list and the monitor page.
- `ip-reject` leaves an invalid address off the list.
- `ip-remove` deletes a saved address after a confirmation.

## How to get to it (user POV)

- Choose `IP addresses` in the sidebar, under `Monitors`.
- Open `/monitored-ips`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- No monitored IP exists yet. A fresh launch is that state.
- `doctor` reports the expected URL and isolated database.

- **Open the list.** Choose `IP addresses`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips`. The heading reads `IP addresses` and the page shows `No IP addresses yet.`
- **Enter the address.** Type the label and address. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Label" --value "Edge"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Address" --value "203.0.113.10"`.
- **Save.** Choose `Add IP`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add IP"`. The page shows `IP added.` and a link named `203.0.113.10`. The label reads `Edge`. The status reads `unknown`.
- **Open the monitor.** Choose that address. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "203.0.113.10"`. The heading reads `203.0.113.10`, the label reads `Edge`, and the text `Blocklist results for this sending IP.` is visible. The status is still `unknown`.
- **Confirm the row.** Read it back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select address, label, last_status from monitored_ips"`. The row is `203.0.113.10`, `edge`, `unknown`.
- **Reject a bad value.** Return to the list and submit `not-an-ip`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Address" --value "not-an-ip"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add IP"`. The page shows `The address field must be a valid IP address.` and has no link named `not-an-ip`.
- **Proof.** Return to the saved list and capture it before removing the address. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/add-ip/list.aria.txt`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/add-ip/list.png`. Both show `Open Deliverability`, `203.0.113.10`, and `Edge`.
- **Remove.** Open the saved monitor, choose `Remove`, and confirm in the dialog. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips/1`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Remove"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Remove" --within-role dialog --within-name "Remove 203.0.113.10?"`. The list shows `No IP addresses yet.`

## Gotchas

- The stored label is lowercased. The page shows it with the first letter capitalized. Assert `Edge` on screen and `edge` in the database.
- `203.0.113.10` is the documentation address this recipe uses. `unknown` means no blocklist check has run. Do not choose `Check now` during this recipe. That button queries public DNS lists inside the request.
- The first saved address is `/monitored-ips/1` only on a fresh database. If the remove step cannot open that URL, the database was not at the baseline.
- The list's `Remove` control and the dialog's `Remove` control share a name. Confirm with `--within-role dialog`.
- `Monitors` starts expanded. If `IP addresses` is not visible, choose the `Monitors` button before the link.
