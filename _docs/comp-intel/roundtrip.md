# Roundtrip.email

- URL: [roundtrip.email](https://roundtrip.email/)
- Read: 19 Dec 2026, homepage.

Roundtrip is a free message test plus 24/7 mail-server monitoring. The free loop is: copy an address, send mail, get a 0 to 100 score and plain-English fixes. Public test records are purged after 24 hours.

## What they have over us

On the message test:

- Rspamd and SpamAssassin on the same copy.
- Gmail 102 KB clipping check.
- Link verification.
- SPF, DKIM, DMARC, and alignment.
- DMARC XML and TLS-RPT reports.
- DNS drift.
- Post-quantum TLS checks on MX, which is a niche ops feature.

On monitoring:

- Round-trip delivery probes as often as every 15 minutes.
- MX TLS expiry.
- 24+ blocklists.
- Telemetry for 37 mail platforms: queues, disk, OOM, fail2ban, Rspamd.
- Collectors: Zabbix, Prometheus, OpenTelemetry, WHM.
- Alerts to Slack, Teams, Pushover, Jira, PagerDuty, webhooks.

## Where we already match

A received copy, authentication results, and blocklist checks. We do not run a filter, check clipping, or probe delivery RTT.

## Gaps that matter

Dual filter scores. Clipping. Link checks. DMARC and TLS-RPT reports later. Delivery probes are an MTA ops product. Useful if this app grows toward operators who run their own mail servers. Not required for seed placement.

## Do not copy

Quantum TLS marketing, Zabbix, and platform telemetry. Steal the message grader: two filters, clipping, links, auth.
