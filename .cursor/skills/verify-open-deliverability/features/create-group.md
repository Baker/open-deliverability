# Create a group

Create a group lets a signed-in person name a set of monitors on the current team and open that set. A second group with the same name is refused on the Groups form. An import row reuses an existing name. A new group has no members.

## Sub-features

- `group-empty` shows the empty list.
- `group-save` stores a required name and an optional description, then shows the group on the list and its own page.
- `group-duplicate` refuses a second group with the same name.

## How to get to it (user POV)

- Choose `Groups` in the sidebar, under `Monitors`.
- Open `/groups`.
- On a monitor page with no groups yet, choose `Edit`, then choose `Create one`.
- On an import review, select a ready row, open the pencil, choose `Add a group`, and save a `New group` name.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- No group exists yet. A fresh launch is that state.
- `doctor` reports the expected URL and isolated database.

- **Sign in.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Create one.** Save an IP, open it, choose `Edit`, and choose `Create one`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "IP addresses" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Label" --value "Edge"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Address" --value "203.0.113.10"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add IP"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "203.0.113.10"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Edit"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Create one"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Groups"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No groups yet."`.
- **Open the list.** Choose `Groups` in the sidebar. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Groups" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Groups"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No groups yet."`.
- **Enter the group.** Type the name and description. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Name" --value "Outbound"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Description" --value "Shared pool"`.
- **Save.** Choose `Create group`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Create group"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Group created."`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Outbound"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No IP addresses in this group."`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No domains in this group."`.
- **Open the group from the list.** Return to the list. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /groups`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "Outbound"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "0 IPs and 0 domains"`. Choose `Outbound`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Outbound"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Outbound"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Shared pool"`.
- **Confirm the row.** Read it back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select name, description from groups" --expect "outbound	Shared pool"`.
- **Duplicate name.** Return to the list and submit `Outbound` again. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /groups`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Name" --value "Outbound"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Create group"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "The name has already been taken."` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from groups" --expect "1"`.
- **Proof.** Capture the list with the saved group. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /groups`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/create-group/list.aria.txt`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/create-group/list.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "Outbound"`.

## Gotchas

- The stored name is lowercased and trimmed. The page capitalizes the first letter. Assert `Outbound` on screen and `outbound` in the database. Name uniqueness is per team.
- The Groups form refuses a second `Outbound`. An import row that saves `New group` `Outbound` reuses the existing group.
- Description is a textbox named `Description`, not a separate role. Its stored value keeps the capitalization the person typed.
- `groups` is the table name. The query above is the second view of the name, together with the group page.
- The toast reads `Group created.` The group page and the database row are the proof that it was saved.
