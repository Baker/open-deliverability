# Domain DNS health (MX, SPF, and DMARC)

Domain monitors show a DNS health section with the latest MX, SPF, and DMARC checks: mail routing, sender policy, DMARC policy at `_dmarc.<domain>` with organizational-domain fallback, include chains, lookup limits, and copy for problems. Checks run on the 30-minute sweep and when the user chooses Check now on a domain.

## Sub-features

- `dns-empty` shows the DNS health section before any check has run with the first-check copy.
- `dns-mx-ok` shows MX hosts after a successful lookup.
- `dns-spf-ok` shows a valid SPF record and optional include chain after a successful lookup.
- `dns-spf-missing` shows no SPF TXT record.
- `dns-spf-unchecked` shows SPF not evaluated yet (legacy MX-only rows saved before SPF checks).
- `dns-spf-permerror` shows SPF permanent errors (multiple records, syntax, lookup limits, void lookups, include loops, includes with no SPF, too many MX hostnames).
- `dns-spf-macro` shows macro mechanisms as not evaluated without a sender IP.
- `dns-spf-warnings` shows SPF warnings such as `+all`, `?all`, or missing `all`.
- `dns-dmarc-ok` shows an enforced DMARC policy (`p=quarantine` or `p=reject`) with parsed tags and `rua`.
- `dns-dmarc-none` shows `p=none` monitor-only policy.
- `dns-dmarc-missing` shows no DMARC record after subdomain and organizational-domain lookups.
- `dns-dmarc-multiple` shows more than one `v=DMARC1` TXT at the queried name.
- `dns-dmarc-invalid` shows DMARC parse or policy errors with sanitized reasons.
- `dns-dmarc-org-fallback` shows copy when the organizational domain's record is used.
- `dns-dmarc-warnings` shows `pct` below 100 or a weaker `sp` than `p`.
- `dns-last-good` keeps the last successful SPF, DMARC, or MX snapshot when a lookup fails.
- `dns-stale` labels results older than about 90 minutes as stale.
- `dns-check-now` queues DNS health alongside blocklists when choosing Check now on a domain.
- `dns-poll` refreshes DNS health after Check now while results are pending.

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
- **Open the monitor.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "mail.example"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "mail.example"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "DNS health"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "The first check runs within 30 minutes, or choose Check now."`.
- **Check now.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Check now"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Checks queued."`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Sender policy (SPF)"`.
- **DMARC on monitor.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "DMARC policy"`.
- **Confirm persistence.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select monitored_domain_id from domain_dns_health"` and expect a row after sync queue work completes.
- **Proof.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/domain-dns-health/monitor.png` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"`.

## Gotchas

- `QUEUE_CONNECTION=sync` runs blocklist and DNS health jobs inside the Check now request. Wait for the DNS health lines to appear after submit.
- The verification DNS stub does not publish SPF records by default. A live Check now on a fresh domain usually stores SPF status `none`. Seed `domain_dns_health` in the isolated database or use `scripts/m5b-dns-health-seeds.go` to prove other states in screenshots.
- Domain Check now toast reads `Checks queued.` Blocklist-only copy was `Blocklist check queued.`
- The DNS health section appears only on domain monitors, not IP monitors. IP monitors show Reverse DNS instead; see [IP reverse DNS](./ip-reverse-dns.md).
- PR screenshot capture for M5b uses `scripts/capture-m5b-pr-screenshots.mjs` after `launch`, with real `dnshealth.Check` output from `scripts/m5b-dns-health-seeds.go`.