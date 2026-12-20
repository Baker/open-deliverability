# Unspam

- URL: [unspam.email](https://unspam.email/)
- Example report: [unspam.email/results/example](https://unspam.email/results/example)
- Read: 19 Dec 2026, homepage and example report. Review roundups put paid use from a $5 monthly minimum, with a free monthly allowance.

Unspam is a pre-send tester: spam score, placement, client previews, and a long checklist. The example report is the best public spec for a scored message test.

## What they have over us

The example report scores 35/100 and orders fixes by impact:

1. IP blacklists, with the lists named.
2. HTML body practices: long URLs, link count, obfuscated text, text-to-image ratio.
3. DMARC policy still at `p=none`.
4. Missing List-Unsubscribe.
5. BIMI, skipped until DMARC is enforced.

Passing checks on the same report: SPF, DKIM, domain lists, reverse DNS and HELO alignment, domain suffix, domain age, subject line, broken links, body links, short URLs, SpamAssassin, accessibility.

The homepage adds:

- Placement on 10 mailboxes across about 7 providers, including Outlook focused versus other.
- Client previews on 55+ clients, dark mode, and an AI heatmap.
- Scheduled tests that email the score.
- DMARC report collection on the custom plan.
- REST API, OpenAPI, and an MCP server on the custom plan.

The score is 0 to 100 from authentication, reputation, lists, and content. A failed SPF, DKIM, or DMARC check flags high risk even if the number looks fine.

## Where we already match

Blocklist checks and seed placement. We show authentication pass/fail. We do not score, order fixes, inspect HTML, or preview clients.

## Gaps that matter

Ordered findings on a seed test. DMARC policy, not only pass/fail. List-Unsubscribe. rDNS and HELO. Body and link checks. SpamAssassin. Outlook Focused versus Other. Shareable or at least durable reports.

Client previews and heatmaps are a different product.

## Do not copy

The point values. Unspam gives +58 for fixing lists and +1 for BIMI. The order is useful. The arithmetic is marketing. Also skip the small 10-mailbox panel as a model. Our operator panel can be larger.
