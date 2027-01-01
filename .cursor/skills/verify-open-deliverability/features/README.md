# Open Deliverability verification map

This directory is the maintained source for verifying the user-facing behavior of Open Deliverability. Read the index before driving the app, then use the matching feature file as the recipe.

## Baseline preconditions

- Launch with `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability launch` and use the URL it prints. Do not open port 8000.
- Replay every recipe with `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability drive`. Drive cleans up, launches, runs `doctor`, executes each recipe command, and cleans up between features.
- The isolated database has `admin@example.com` and `user@example.com`, password `password`. `admin@example.com` is the operator. `user@example.com` is not. Each account owns one team: `Admin` and `Regular`.
- `SEED_TRIGGER_DOMAIN` is `seed.example.com`. Each account has four trigger addresses on that domain. No IP, domain, group, or seed inbox exists yet.
- The queue worker and the scheduler are not running. `QUEUE_CONNECTION=sync`.
- Launch starts a DNS stub and sets `DNSBL_NAMESERVER`. The stub answers NXDOMAIN except `10.113.0.203.zen.spamhaus.org`, which returns `127.0.0.2`.
- Run `doctor` and require the printed URL, database path, and revision.
- Never drive an instance that this launch did not start.
- The browser viewport is 1280×800.

## Driving conventions

- Start every recipe from the baseline state unless its preconditions say otherwise.
- Prefer ARIA roles and accessible names over CSS selectors or DOM position.
- Success notices appear as a toast outside `<main>`. Assert that text with `browser see --text` immediately after the action. `browser text` does not print it.
- Treat every command as literal. Keep quoted names and flags unchanged.
- Run browser actions through `control-open-deliverability browser`.
- The binary path is `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability`.
- Restore the baseline after a mutation by running cleanup and launch. Do not remove proof artifacts during cleanup.

## Proof and skip reporting

- Capture the user action and the resulting state, not only the final screen.
- UI proof includes an ARIA snapshot and a screenshot with `Open Deliverability` visible.
- Mutation proof includes the saved value on a second page and a `SELECT` from the isolated database.
- Record the feature ID and entry point used with every artifact.
- Report an unreachable path with the attempted command and the unmet precondition.
- Do not report a skipped entry point as verified through a different path.

## Feature entry contract

Each feature file starts with an H1 title and one paragraph describing the user-visible behavior. It then uses exactly four H2 sections in this order.

1. `Sub-features` lists short IDs with one line for each behavior.
2. `How to get to it (user POV)` lists every user entry point.
3. `Driving it with control-open-deliverability` starts with `Preconditions:` and uses labeled bullets that pair each user action with an exact command and observable result.
4. `Gotchas` lists traps that can waste or invalidate a verification run.

## Features

- [Log in](./log-in.md) covers the home page, `/login`, the Forgot password link, a wrong password, the dashboard after a real sign-in, the Team folder, and the account button on that dashboard.
- [Password reset](./password-reset.md) covers requesting a reset link, opening that link from the log mail, saving a new password, and signing in with it.
- [User settings](./user-settings.md) covers changing the name and email, confirming the new address, changing the password, the Name and Email sections, and the vertical Settings and Security tabs.
- [Team](./team.md) covers the Overview page, renaming the team, the Members page, two-factor marks on Members, pending invitations on Members, the account teams page, inviting the other launch account, the pending invitation on that account page, accepting that invitation, sharing monitors, switching teams, the refusals for a member invite and a last owner, and leaving the last team.
- [Two-factor authentication](./two-factor.md) covers password confirmation, authenticator setup, the one-time recovery-code reveal with copy and download, a later hidden state with the last generated time, regenerating codes, a challenged login, turning two-factor off, the Password section, and the vertical Settings and Security tabs on the security page.
- [Add an IP address](./add-ip.md) covers the empty list, a saved address, a rejected address, and removing it.
- [Add a domain](./add-domain.md) covers the empty list, a saved domain, a rejected name, and removing it.
- [Import IP addresses](./import-ips.md) covers a CSV range, the review tables, a row label and group, the addresses that land on the list, and dismissing the import banner until the next IP import.
- [Import domains](./import-domains.md) covers a CSV URL, the normalized host, a row label and group, a rejected domain, and dismissing the import banner until the next domain import.
- [Import history](./import-history.md) covers the empty combined history page, a finished import, a later draft, IP and domain rows together, and opening those imports again.
- [Create a group](./create-group.md) covers a named group, its empty membership, and a duplicate name.
- [Seed list](./seed-list.md) covers the four trigger addresses, the empty panel, the CSV download, and rotation.
- [Register](./register.md) covers creating an account with a company name, confirming that email, the team named from that company, the four trigger addresses that account receives, and the refusal of a later signup on the admin blocklist page.
- [Check now and listing history](./check-now.md) covers Check now, a listed Spamhaus ZEN result, and a listing that stays open after a later check.
- [Group membership](./group-membership.md) covers adding a saved IP to a group, removing it, saving groups from the monitor Edit dialog, the list count, and attaching imported addresses.
- [Seed tests](./seed-tests.md) covers the empty seed-test list and the link to the seed list.
- [Admin blocklists](./admin-blocklists.md) covers the masked query zone and the refusal of a regular user.

Admin seed inboxes are not in this map. The seed panel stays empty until an operator adds a real mailbox, and this harness has none. A completed seed test stays off this map because the harness has no Inbound Parse and no mailbox.
