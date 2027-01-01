# Mailook.ai

- URL: [mailook.ai](https://www.mailook.ai/)
- Demo report: [app.mailook.ai/spam-reports/demo](https://app.mailook.ai/spam-reports/demo)
- Read: 19 Dec 2026. The demo report is dated 4 May 2021. The homepage still says inbox spam check is coming soon.

Mailook is a scored message and domain audit. The demo is old and still a good template: a 0 to 100 score, a long IP and domain blacklist grid, SpamAssassin, SPF, DKIM, DMARC, reverse DNS, domain age, and List-Unsubscribe.

## What they have over us

- A deliverability score out of 100, with more than 120 checkpoints claimed on the homepage.
- IP and domain checks against 100+ lists. The demo names a long public set, including Invaluement, PhishTank, URLhaus, and lists we already query.
- SPF, DKIM, and DMARC with the usual subchecks: duplicate records, `?all`, `ptr`, policy tag, alignment.
- Reverse DNS, including mail-server IP matching.
- Domain age.
- List-Unsubscribe, including a partial-setup warning.
- Public share links for reports.
- A dashboard of past reports.
- Fix tips and tutorials.

Inbox placement is advertised as coming soon. Do not treat Mailook as a seed-test competitor until that ships.

## Where we already match

Blocklist checks, including many of the zones on their demo grid. Authentication results on a received copy. We do not score the message or publish a share link.

## Gaps that matter

The demo report structure: score optional, but the sections are right. Blacklists, SpamAssassin, SPF, DKIM, DMARC, rDNS, domain age, unsubscribe. Public share links. History of past tests, which we have as a list of seed tests without the diagnostic sections.

Their blacklist grid includes dead or noisy lists such as SORBS and NiX Spam. Copy the report shape, not the zone list.

## Do not copy

The partner-perk marketplace, and a score that hides which check failed. If we add a score, every lost point has to name the check.
