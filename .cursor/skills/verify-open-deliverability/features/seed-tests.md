# Seed tests

Seed tests lists the team's placement tests. On a fresh verification server the list is empty, and the page points at the seed list.

## Sub-features

- `seed-tests-empty` shows that tests appear after Inbound Parse receives mail.
- `seed-tests-list` opens the seed list from this page.
- `seed-test-auth-alignment` on a test detail page shows SPF/DKIM alignment with the From domain, inbound DMARC pass/fail unchanged, and an authenticated-alignment summary when SPF or DKIM both pass and align.
- `seed-test-unsubscribe` on a test detail page diagnoses List-Unsubscribe and RFC 8058 one-click requirements from stored inbound headers and DKIM `headers_signed`, without fetching unsubscribe URLs.

## How to get to it (user POV)

- Choose `Seed tests` in the sidebar.
- Choose `All tests` on the dashboard.
- Open `/seed-tests`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- No seed test exists. This harness has no Inbound Parse and no mailbox.
- `doctor` reports the expected URL and isolated database.

- **Sign in.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Dashboard entry.** Choose `All tests` on the dashboard. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "All tests"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Seed tests"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Tests appear here after Inbound Parse receives mail at one of your trigger addresses."`.
- **Sidebar entry.** Return to the dashboard and choose `Seed tests`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /dashboard` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Seed tests" --within-role navigation`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Seed tests"`.
- **Seed list link.** Choose `View seed list`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "View seed list"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Seed list"`.
- **Proof.** Return to seed tests and capture the empty list. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /seed-tests`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/seed-tests/list.aria.txt`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/seed-tests/list.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Seed tests"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Tests appear here after Inbound Parse receives mail at one of your trigger addresses."`.
- **Unsubscribe check (precondition).** Seed a row with `dev:unsubscribe-s6-demo` in `APP_ENV=local` against the isolated database, or report the precondition unmet. Open the `S6 demo — one-click pass` test. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /seed-tests/<id>` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "List-Unsubscribe"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "One-click unsubscribe"`.

## Gotchas

- A completed placement needs Inbound Parse and a mailbox. This harness has neither. Do not invent a webhook call to stand in for either system.
- The empty sentence is the baseline, not a failure.
- `seed-test-auth-alignment` needs a stored seed test row. Seed one with the inbound-parse webhook and basic auth (`inbound` / launch env) if the run documents alignment; otherwise report the precondition as unmet.
