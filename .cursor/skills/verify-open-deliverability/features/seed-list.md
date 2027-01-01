# Seed list

The seed list shows the four trigger addresses that start a placement check, and the panel inboxes read over IMAP. On a fresh verification server the panel is empty. A team owner or team admin can retire the trigger addresses and replace them. A member can open the list and cannot rotate.

## Sub-features

- `seed-open` opens the list from seed tests.
- `seed-triggers` shows four addresses on `seed.example.com`.
- `seed-panel-empty` shows that no inbox is connected.
- `seed-csv` downloads the list, with `kind` and `provider` columns.
- `seed-rotate` replaces every trigger address after confirmation.

## How to get to it (user POV)

- Choose `Seed tests` in the sidebar, then `View seed list`.
- Open `/seed-list`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`, who owns the `Regular` team. `admin@example.com` sees the same four addresses for the admin team, not this user's.
- Launch set `SEED_TRIGGER_DOMAIN=seed.example.com`.
- No seed inbox has been added. This harness has no mailbox to add.
- `doctor` reports the expected URL and isolated database.

- **Sign in.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Sidebar entry.** Choose `Seed tests`, then `View seed list`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Seed tests" --within-role navigation` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "View seed list"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Seed list"`.
- **Trigger addresses.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role button --name "Rotate addresses"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see-seed-triggers`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from seed_addresses where active = 1 and address like '%@seed.example.com' and team_id = (select current_team_id from users where email = 'user@example.com')" --expect "4"`.
- **Empty panel.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No seed inboxes are connected yet."`.
- **Confirm the rows.** Read this user's rows back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from seed_addresses where active = 1 and team_id = (select current_team_id from users where email = 'user@example.com')" --expect "4"`.
- **Proof.** Capture the list before rotating. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/seed-list/list.aria.txt` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/seed-list/list.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Seed list"`.
- **CSV.** Choose `Download CSV`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser download --role link --name "Download CSV" --path storage/framework/verify-artifacts/seed-list/list.csv` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser check-seed-csv --path storage/framework/verify-artifacts/seed-list/list.csv`.
- **Rotate.** Return to the list, open the confirmation, and confirm. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /seed-list`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Rotate addresses"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Rotate addresses" --within-role dialog`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Trigger addresses rotated."`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see-seed-triggers-replaced`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from seed_addresses where active = 1 and address like '%@seed.example.com' and team_id = (select current_team_id from users where email = 'user@example.com')" --expect "4"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from seed_addresses where active = 0 and team_id = (select current_team_id from users where email = 'user@example.com')" --expect "4"`.

## Gotchas

- Trigger addresses are random. Assert the domain and the count, not a fixed local part.
- Two controls are named `Rotate addresses` once the dialog is open. The first click has no `--within-role`. The confirming click uses `--within-role dialog` and no `--within-name`. The dialog shows `Rotate these addresses?` as a heading, and that heading is not the dialog's accessible name.
- An unscoped query of active seed addresses also returns the other team's four rows. Scope the query to `user@example.com`.
- Rotation retires the old addresses. Mail to an old address does not start a test. Do not rotate during a proof that still needs the original four.
- `No seed inboxes are connected yet.` is the baseline, not a failure. Adding an inbox is an operator action on `/admin/seed-inboxes` and needs a real mailbox this harness does not have. The CSV lists trigger rows and, when any exist, panel inbox rows.
- `QUEUE_CONNECTION=sync` runs a queued job inside the request. This recipe still cannot prove a placement check, because the harness has no Inbound Parse and no mailbox. Do not invent a webhook call to stand in for either system.
- The four trigger addresses are list items on the page. They are random, so assert the domain and the count rather than a fixed local part.
- The toast reads `Trigger addresses rotated.` The replaced addresses and the database counts are the proof that rotation ran.
