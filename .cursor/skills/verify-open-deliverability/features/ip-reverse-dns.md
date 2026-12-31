# IP reverse DNS (PTR / FCrDNS)

IP monitors show a Reverse DNS section with the latest PTR and forward-confirmed reverse DNS outcome: confirmed PTR, missing PTR, mismatch with forward detail, **partial_no_match** when only the first ten PTR names were checked and none match (unchecked names may still confirm), lookup errors, skipped non-public sending addresses, and truncated lists with unchecked-name chips. Checks run on the 30-minute sweep and when the user chooses Check now on an IP.

## Sub-features

- `rdns-empty` shows the Reverse DNS section before any check has run.
- `rdns-check-now` queues reverse DNS alongside blocklists when choosing Check now on an IP.
- `rdns-skipped` shows the not-checked label for a private address without DNS lookups.

## How to get to it (user POV)

- Open a saved IP from `IP addresses`.
- Choose `Check now` on that IP monitor page.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- A monitored IP exists. Save one with the add-ip recipe if needed.
- `doctor` reports the expected URL and isolated database.

- **Sign in.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Save an IP.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Label" --value "Edge"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Address" --value "93.184.216.10"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add IP"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "93.184.216.10"`.
- **See empty state.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Reverse DNS"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No reverse DNS check yet. Choose Check now to run one."`.
- **Check now.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Check now"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Blocklist and reverse DNS checks queued."` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No reverse DNS (PTR) record"`.
- **Confirm persistence.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select monitored_ip_id from ip_reverse_dns"` and expect a row after sync queue work completes.
- **Proof.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/ip-reverse-dns/monitor.png` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"`.

## Gotchas

- `QUEUE_CONNECTION=sync` runs blocklist and reverse DNS jobs inside the Check now request. Wait for the Reverse DNS line to update after submit.
- The verification DNS stub does not publish PTR for `93.184.216.10`. Benchmarking and documentation-range addresses such as `198.18.0.10` or `203.0.113.10` are skipped and show **Not checked: not a public sending IP**, not **missing**. A live Check now on `93.184.216.10` usually stores status `missing`. Seed `ip_reverse_dns` in the isolated database to prove other labels in screenshots.
- The Reverse DNS section appears only on IP monitors, not domain monitors.
- Domain monitors never receive the `reverse_dns` page prop.