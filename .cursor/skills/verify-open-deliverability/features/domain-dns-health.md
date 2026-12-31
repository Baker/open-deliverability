# Domain DNS health (MX)

Domain monitors show a DNS health section with the latest MX check: records and priority when published, or statuses for no MX, null MX, and lookup errors. Checks run on the 30-minute sweep and when the user chooses Check now on a domain.

## Sub-features

- `dns-empty` shows the DNS health section before any check has run.
- `dns-mx-ok` shows MX hosts after a successful lookup.
- `dns-check-now` queues DNS health alongside blocklists when choosing Check now on a domain.

## How to get to it (user POV)

- Open a saved domain from `Domains`.
- Choose `Check now` on that domain monitor page.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- A monitored domain exists. Save one with the add-domain recipe if needed.
- `doctor` reports the expected URL and isolated database.

- **Sign in.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Save a domain.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-domains`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Label" --value "Mail"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Domain" --value "mail.example"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add domain"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Domain added."`.
- **Open the monitor.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "mail.example"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "mail.example"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "DNS health"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No DNS health check yet."`.
- **Check now.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Check now"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Checks queued."`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "No MX records found"`.
- **Confirm persistence.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select monitored_domain_id from domain_dns_health"` and expect a row after sync queue work completes.
- **Proof.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/domain-dns-health/monitor.png` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"`.

## Gotchas

- `QUEUE_CONNECTION=sync` runs blocklist and DNS health jobs inside the Check now request. Wait for the MX line to appear after submit.
- The verification DNS stub does not publish MX records. A live Check now on a fresh domain usually stores MX status `none`, not `ok`. Seed `domain_dns_health` in the isolated database to prove `ok`, `null_mx`, or `error` in screenshots.
- Domain Check now toast reads `Checks queued.` Blocklist-only copy was `Blocklist check queued.`
- The DNS health section appears only on domain monitors, not IP monitors. IP monitors show Reverse DNS instead; see [IP reverse DNS](./ip-reverse-dns.md).