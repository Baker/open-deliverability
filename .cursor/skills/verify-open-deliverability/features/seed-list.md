# Seed list

The seed list shows the four trigger addresses that start a placement check, and the panel inboxes read over IMAP. On a fresh verification server the panel is empty. The owner can retire the trigger addresses and replace them.

## Sub-features

- `seed-open` opens the list from seed tests.
- `seed-triggers` shows four addresses on `seed.example.com`.
- `seed-panel-empty` shows that no inbox is connected.
- `seed-csv` downloads the same addresses.
- `seed-rotate` replaces every trigger address after confirmation.

## How to get to it (user POV)

- Choose `Seed tests` in the sidebar, then `View seed list`.
- Open `/seed-list`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`. `admin@example.com` sees the same four addresses for the admin team, not this user's.
- Launch set `SEED_TRIGGER_DOMAIN=seed.example.com`.
- No seed inbox has been added. This harness has no mailbox to add.
- `doctor` reports the expected URL and isolated database.

- **Sidebar entry.** Choose `Seed tests`, then `View seed list`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /seed-tests` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "View seed list"`. The heading reads `Seed list`.
- **Trigger addresses.** Count the addresses. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser text`. The main text contains four lines ending in `@seed.example.com` and the button `Rotate addresses`.
- **Empty panel.** The same text contains `No seed inboxes are connected yet.`
- **Confirm the rows.** Read this user's rows back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select address, active from seed_addresses where active = 1 and team_id = (select current_team_id from users where email = 'user@example.com')"`. Four rows end in `@seed.example.com` and `active` is `1`.
- **Proof.** Capture the list before rotating. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/seed-list/list.aria.txt` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/seed-list/list.png`. Both show `Open Deliverability`, `Seed list`, and `@seed.example.com`.
- **CSV.** Choose `Download CSV`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser download --role link --name "Download CSV" --path storage/framework/verify-artifacts/seed-list/list.csv`. The saved file has a header `address,kind,provider` and four `trigger` rows whose addresses end in `@seed.example.com`.
- **Rotate.** Return to the list, open the confirmation, and confirm. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /seed-list`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Rotate addresses"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Rotate addresses" --within-role dialog`. The page shows `Trigger addresses rotated.` The four addresses on screen are different from the four in the earlier query, and they still end in `@seed.example.com`.

## Gotchas

- Trigger addresses are random. Assert the domain and the count, not a fixed local part.
- Two controls are named `Rotate addresses` once the dialog is open. The first click has no `--within-role`. The confirming click uses `--within-role dialog` and no `--within-name`. The dialog shows `Rotate these addresses?` as a heading, and that heading is not the dialog's accessible name.
- An unscoped query of active seed addresses also returns the other team's four rows. Scope the query to `user@example.com`.
- Rotation retires the old addresses. Mail to an old address does not start a test. Do not rotate during a proof that still needs the original four.
- `No seed inboxes are connected yet.` is the baseline, not a failure. Adding an inbox is an operator action on `/admin/seed-inboxes` and needs a real mailbox this harness does not have.
- The queue worker is not running, so this recipe cannot prove a placement check. Do not invent a webhook call to stand in for Inbound Parse.
