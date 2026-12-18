# Create a group

Create a group lets a signed-in person name a set of monitors and open that set. A second group with the same name is refused. A new group has no members.

## Sub-features

- `group-empty` shows the empty list.
- `group-save` stores a name and description and shows the group on the list and its own page.
- `group-duplicate` refuses a second group with the same name.

## How to get to it (user POV)

- Choose `Groups` in the sidebar, under `Monitors`.
- Open `/groups`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- No group exists yet. A fresh launch is that state.
- `doctor` reports the expected URL and isolated database.

- **Open the list.** Choose `Groups`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /groups`. The heading reads `Groups` and the page shows `No groups yet.`
- **Enter the group.** Type the name and description. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Name" --value "Outbound"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Description" --value "Shared pool"`.
- **Save.** Choose `Create group`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Create group"`. The page shows `Group created.` The heading reads `Outbound`. The page shows `No IP addresses in this group.` and `No domains in this group.`
- **Open the group from the list.** Return to the list. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /groups`. The link is named `Outbound` and the membership line reads `0 IPs and 0 domains`. Choose `Outbound`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Outbound"`. The heading reads `Outbound` and the page shows `Shared pool`.
- **Confirm the row.** Read it back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select name, description from groups"`. The row is `outbound`, `Shared pool`.
- **Duplicate name.** Return to the list and submit `Outbound` again. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /groups`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Name" --value "Outbound"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Create group"`. The page shows `The name has already been taken.` The database still has one group.
- **Proof.** Capture the list with the saved group. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/create-group/list.aria.txt` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/create-group/list.png`. Both show `Open Deliverability` and `Outbound`.

## Gotchas

- The stored name is lowercased and trimmed. The page capitalizes the first letter. Assert `Outbound` on screen and `outbound` in the database.
- Description is a textbox named `Description`, not a separate role. Its stored value keeps the capitalization the person typed.
- `groups` is the table name. The query above is the second view of the name, together with the group page.
