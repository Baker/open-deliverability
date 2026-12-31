# Seed tests

Seed tests lists the team's placement tests. On a fresh verification server the list is empty, and the page points at the seed list.

## Sub-features

- `seed-tests-empty` shows that tests appear after Inbound Parse receives mail.
- `seed-tests-list` opens the seed list from this page.
- `seed-test-auth-alignment` on a test detail page shows SPF/DKIM alignment with the From domain, inbound DMARC pass/fail unchanged, and an authenticated-alignment summary when SPF or DKIM both pass and align.
- `seed-test-link-hosts` on a test detail page lists link hosts extracted from plain text and HTML bodies at ingest, with per-host counts, public IP labelling, informational same-org vs third-party alignment with From, an omitted count when more than fifty unique hosts exist, `No links found` when recorded but empty, and `not recorded for this test` when diagnostics are absent on older rows.
- `seed-test-link-blocklists` on a test detail page shows link blocklist scan status per extracted host (`listed`, `listed_broader` amber when only UCEPROTECT L2/L3 hit, `clean`, `not_checked` when no applicable lists are enabled, `incomplete`, `error`, scan `pending` or stale pending with retry copy, `no links`, or `not recorded`), delist links from the catalog, next-step guidance, listings with decoded return-code meaning (URIBL/SURBL/DBL plain language, raw code when unknown), failed checks beside listings, and sanitized lookup issues without private zones or resolver error text.
- `seed-test-sending-ip` on a test detail page shows the sending IP from SPF `ip_address` only (with IPv4/IPv6 badge or `unknown`), forward-confirmed reverse DNS status (`Reverse DNS confirmed`, missing PTR, mismatch, lookup error, or skipped for private/local IPs), PTR names with an unchecked count when more than ten exist, and sanitized lookup error text without raw resolver messages.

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

## Gotchas

- A completed placement needs Inbound Parse and a mailbox. This harness has neither. Do not invent a webhook call to stand in for either system.
- The empty sentence is the baseline, not a failure.
- `seed-test-auth-alignment` needs a stored seed test row. Seed one with the inbound-parse webhook and basic auth (`inbound` / launch env) if the run documents alignment; otherwise report the precondition as unmet.
