# Group membership

Group membership lets a signed-in person put a saved IP from the current team into a group, take it out, and see that address on the group page. The group list shows the member count. The monitor Edit dialog saves the checked groups. An import row can attach the new addresses to a group.

## Sub-features

- `member-add` adds a saved IP to a group.
- `member-remove` takes that IP out of the group.
- `member-edit` saves the groups checked on the monitor Edit dialog.
- `member-count` shows `1 IP and 0 domains` on the group list.
- `member-row` stores the membership.
- `member-import` attaches imported addresses to the group chosen on the import row.

## How to get to it (user POV)

- Open a group from `Groups`, choose `Choose an IP`, pick the address, and choose `Add IP`.
- On that group page, choose the member `Remove` to take the IP out.
- Open a saved IP, choose `Edit`, check the group, and save.
- On an import review, select a ready row, open the pencil, and save a group. The import attaches that group.
- Open a group, choose `Choose a domain`, pick the domain, and add it. The same page removes a domain member.
- Open a saved domain, choose `Edit`, check the group, and save.
- On a domain import review, select a ready row, open the pencil, and save a group. The import attaches that group.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- No IP or group exists yet. A fresh launch is that state.
- `doctor` reports the expected URL and isolated database.

- **Sign in.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Save the address.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Label" --value "Edge"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Address" --value "203.0.113.10"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add IP"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "203.0.113.10"`.
- **Create the group.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /groups`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Name" --value "Outbound"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Create group"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Outbound"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No IP addresses in this group."`.
- **Add the IP.** Choose `Choose an IP`, pick `203.0.113.10, Edge`, and choose `Add IP`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Choose an IP"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role checkbox --name "203.0.113.10, Edge"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add IP"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "203.0.113.10"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser missing --text "No IP addresses in this group."`.
- **Remove, then add from the IP.** Remove the membership from the member row, open the saved IP, choose `Edit`, check `Outbound`, and save. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Remove" --within-role listitem`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Remove" --within-role dialog --within-name "Remove 203.0.113.10?"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No IP addresses in this group."`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips/1`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Edit"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role checkbox --name "Outbound"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Save" --within-role dialog --within-name "Edit IP"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /groups/1` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "203.0.113.10"`.
- **Confirm the list.** Return to the group list. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /groups` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "1 IP and 0 domains"`.
- **Confirm the row.** Read it back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from group_monitored_ip" --expect "1"`.
- **Add from an import.** Upload the IP fixture, set the ready range to `Outbound`, and run the import. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Import"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser upload --label "CSV file" --file .cursor/skills/verify-open-deliverability/fixtures/ips.csv --within-role dialog --within-name "Import IP addresses"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Upload" --within-role dialog --within-name "Import IP addresses"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role checkbox --name "Select 203.0.113.8/30"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Edit 203.0.113.8/30"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser select --label "Group" --option "Outbound" --within-role dialog --within-name "Edit 203.0.113.8/30"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Save" --within-role dialog --within-name "Edit 203.0.113.8/30"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Import"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Finished"`.
- **Confirm the import membership.** Open the group and read the rows back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /groups/1`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "203.0.113.8"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "203.0.113.10"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from group_monitored_ip" --expect "4"`.
- **Proof.** Capture the group page. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/group-membership/group.aria.txt`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/group-membership/group.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "203.0.113.10"`.

## Gotchas

- The picker button is named `Choose an IP`. The checkbox name is the address, a comma, and the capitalized label.
- `Add IP` is disabled until a checkbox is chosen.
- The group page `Remove` beside the heading deletes the group. The member `Remove` is inside the member row. Scope that click with `--within-role listitem`.
- The stored group name is `outbound`. The page shows `Outbound`.
- The first saved IP is `/monitored-ips/1` and the first group is `/groups/1` only on a fresh database.
- Domain membership uses `Choose a domain` on the same group page. This recipe covers the IP paths.
- Adding or removing a member, and saving groups from Edit, show a toast such as `IP added.` or `IP updated.` The group page and the database row are the proof.
- The import pencil is named `Edit 203.0.113.8/30`. `203.0.113.10` is already monitored, so that address stays off the import. The other three range addresses join `Outbound` beside `203.0.113.10`.
