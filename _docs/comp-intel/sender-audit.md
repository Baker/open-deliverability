# Sender Audit

- URL: [senderaudit.com](https://senderaudit.com/)
- Free test: [senderaudit.com/en/email-deliverability-test](https://senderaudit.com/en/email-deliverability-test)
- Pricing: [senderaudit.com/pricing](https://senderaudit.com/pricing)
- Was: scanmy.email. The old results URL in the notes dropped the connection on 19 Dec 2026.
- Read: 19 Dec 2026, homepage, free test, and pricing.

Sender Audit is the free-tools funnel plus paid monitoring. Send a message, get a score in under a minute, no signup. Eleven public DNS tools sit next to the test. Paid plans add DMARC, TLS-RPT, seed addresses, teams, and an API.

## What they have over us

The free test claims 40+ checks:

- SPF, DKIM, DMARC, BIMI, DNSSEC
- IP blocklists
- IP reputation from Sender Score and AbuseIPDB
- SpamAssassin and Rspamd
- TLS
- Content: links, images, tracking, readability
- Google and Yahoo 2024 bulk-sender rules
- Client rendering for Gmail, Outlook, Apple Mail, and French webmails

Standing product:

- DMARC aggregate reports, with sources classed as authorized, misaligned, or suspicious
- TLS-RPT, MTA-STS, DANE
- DNS scan every 48 hours on free, every 12 hours from Pro
- Alerts on DNS changes, RBL listings, and expirations
- Seed addresses on paid plans
- Groups per client, roles, alerts to a shared mailbox
- REST API on Team and above
- Free plan: 1 domain, 1 IP, 1 seed, 10,000 DMARC messages a month

Free tools, no signup: SPF checker and generator, DKIM checker, DMARC checker and generator, BIMI checker, blocklist checker, header analyzer, TLS-RPT checker, MTA-STS checker, DNS checker.

## Where we already match

Blocklist monitors and seed placement. We have more DNSBL coverage than their free test advertises. We do not offer public tools, DMARC reports, DNS drift alerts, or a message score.

## Gaps that matter

Public diagnostic tools. DNS drift on monitored domains. DMARC reports. Google and Yahoo compliance as a checklist on a seed test: alignment, one-click unsubscribe, TLS. Alerts. Groups already exist here. Shared alert destinations do not.

## Do not copy

Hosted rendering, and a score as the whole product. The free tools and the DNS monitor are the parts that fit an open-source deliverability app.
