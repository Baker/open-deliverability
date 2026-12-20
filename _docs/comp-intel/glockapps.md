# GlockApps

- URL: [glockapps.com](https://glockapps.com/)
- Seed domain in the notes: `glockapps.com` (SES)
- Old shared report in the notes: 28 Aug 2020
- Read: 19 Dec 2026, homepage. Review roundups from Nov 2026 put paid plans from about $59 to $85 per month, with a free tier of a couple of test credits.

GlockApps is the closest commercial match to what this app is trying to be, plus a pile of diagnosis on top. Inbox Insight is the spam and placement test. The same site sells DMARC analytics, IP reputation monitors, uptime checks, and a Postmaster wrapper.

## What they have over us

Placement and seed workflow:

- A large seed panel. Current marketing and reviews say 115+ addresses and 34+ providers, including Gmail, Outlook, Yahoo, AOL, Zoho, Proton, Mail.ru, Yandex, and a long European list.
- Placement as Inbox, Tabs, Spam, or Missing, by provider.
- Smart tests: one auto-updating proxy address instead of pasting the whole list.
- Automatic tests for cold outreach, with alerts when placement drops.
- Custom seed emails on enterprise: add any address to the panel.
- Shareable public report links. PDF export and white label.
- Mailbox and ESP integrations: Gmail, Google Workspace, Amazon, Mailgun, SendGrid, Outlook, Mailjet, Klaviyo, HubSpot, SparkPost, Mailchimp.

Diagnosis on the same test:

- SpamAssassin, Barracuda, Microsoft EOP, Proofpoint, and a Google filter score.
- Content analysis: message size, images, links, HTML.
- IP analytics: the chain of IPs, a blocklist record per IP, placement per IP, rDNS and HELO on the primary IP.
- Domain analytics and blocklist monitoring, including DKIM alignment.
- SPF, DKIM, and DMARC checks.
- Link checks against Spamhaus DBL, Invaluement, and SURBL.

Monitoring around the test:

- Google Postmaster Tools v2, with history and alerts.
- DMARC Analyzer.
- IP reputation monitors and alerts when SPF, DKIM, or DMARC records change.
- REST API on every plan, and an MCP connector.
- Alert channels named in reviews: email, Slack, Telegram, PagerDuty.

## Where we already match

We run a seed panel the operator owns, record Gmail tabs, show headers, and check IP and domain blocklists on a schedule. Our panel can include any IMAP inbox. Their custom-seed feature is the paid version of that.

Our 2020 notes are old. The product now sells Postmaster, DMARC, API, and MCP. The core test is still placement plus diagnosis.

## Gaps that matter

IP analytics on a seed test: which IP sent, whether rDNS and HELO look right, and placement next to that IP. Link checks against the domain catalog. Alignment, not only pass/fail. A shareable report. Alerts on placement and on listings. Postmaster.

A proxy seed address is a nice workflow improvement. It is less important than explaining the test.

## Do not copy

The uptime monitor for websites, the consultant upsell, and a rented seed farm. We already chose operator-owned IMAP. Keep that.
