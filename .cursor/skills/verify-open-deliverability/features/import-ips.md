# Import IP addresses

Import IP addresses lets a signed-in person upload a CSV, review the normalized addresses and ranges that will be added, and see invalid or duplicate rows before the import runs. A `/30` becomes one monitor for each address in the range. Selecting a ready row opens a cog that can set that row's label and group.

## Sub-features

- `ip-import-review` shows the masked range in the ready table and lists the invalid address and the duplicate in the skipped table.
- `ip-import-edit` saves a label and a new group on the selected ready row.
- `ip-import-save` stores each address from the range, with that label and group, and skips the duplicate and the invalid row.

## How to get to it (user POV)

- Choose `IP addresses` in the sidebar, under `Monitors`, then choose `Import`.
- Open `/monitored-ips/import`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- No monitored IP exists yet. A fresh launch is that state.
- `doctor` reports the expected URL and isolated database.

- **Sign in.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Open the list.** Choose `IP addresses`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "IP addresses"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role button --name "Import"`.
- **Upload the CSV.** Choose `Import`, then upload the fixture. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Import"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser upload --label "CSV file" --file .cursor/skills/verify-open-deliverability/fixtures/ips.csv --within-role dialog --within-name "Import IP addresses"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Upload" --within-role dialog --within-name "Import IP addresses"`.
- **Review.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Review IP addresses"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "203.0.113.8/30"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "4 monitors"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "4 addresses or domains will be imported."`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Will not be imported"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Invalid address"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Duplicate in file"`.
- **Edit the row.** Select the range, open the cog, and save a label and a new group. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role checkbox --name "Select 203.0.113.8/30"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Edit 203.0.113.8/30"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Edit 203.0.113.8/30"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Label" --value "Desk" --within-role dialog --within-name "Edit 203.0.113.8/30"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser select --label "Group" --option "Add a group" --within-role dialog --within-name "Edit 203.0.113.8/30"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "New group" --value "Edge" --within-role dialog --within-name "Edit 203.0.113.8/30"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Save" --within-role dialog --within-name "Edit 203.0.113.8/30"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Desk"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Edge"`.
- **Import.** Choose `Import` on the review page. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Import"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Finished"`.
- **Confirm the list.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "203.0.113.8"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "203.0.113.11"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser missing --role link --name "not-an-ip"`.
- **Confirm the rows.** Read them back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select address, label, last_status from monitored_ips order by address" --expect "203.0.113.8	desk	unknown"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select name from groups" --expect "edge"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from group_monitored_ip" --expect "4"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from monitored_ips" --expect "4"`.
- **Proof.** Capture the finished list. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/import-ips/list.aria.txt` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/import-ips/list.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "203.0.113.8"`.

## Gotchas

- `203.0.113.8/30` is masked to `203.0.113.8` through `203.0.113.11`. The later `203.0.113.8` row is the duplicate.
- The queue runs inside the import request here, so the review page shows `Finished` without a worker.
- The CSV label `edge` is stored on each imported address until the cog replaces it. The cog appears only after the row checkbox is selected. `Add a group` reveals the new-group field.
- This recipe opens `Import` from the list dialog. `/monitored-ips/import` is another way in.
