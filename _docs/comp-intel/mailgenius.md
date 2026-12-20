# MailGenius

- URL: [mailgenius.com](https://www.mailgenius.com/)
- Seed domain in the notes: `test.mailgenius.com` (Postmark)
- Example report: [app.mailgenius.com/spam-test/example-1](https://app.mailgenius.com/spam-test/example-1)
- Read: 19 Dec 2026, homepage.

MailGenius is a message tester with a free public test. You send mail to an address they give you, then read a score and a checklist. Paid plans add volume, monitoring, and alerts. Some reviews say the placement view is simulated. Treat inbox-placement claims carefully. The checklist is the useful part.

## What they have over us

The homepage lists the checks:

- SPF record against best practices
- DKIM signature
- DMARC, including alignment with SPF and DKIM
- Reverse DNS matching the HELO FQDN
- Domain suffix
- Domain, IP, and body blacklists
- Domain age
- Broken links
- Short URLs
- Subject line length and structure
- List-Unsubscribe, including one-click
- HTML body practices, including text-to-image ratio
- BIMI eligibility

Paid tiers add real-time blacklist scanning, monitoring, and alerts. The free test is hosted on a public link.

## Where we already match

We show SPF, DKIM, and DMARC from the inbound copy. We check IP and domain blocklists on monitors. We do not inspect the body, rDNS, unsubscribe headers, or BIMI.

## Gaps that matter

This is the checklist a seed test should grow into. Most of it is a parse of headers we already store, plus DNS we can already do:

- Alignment
- rDNS and HELO
- List-Unsubscribe
- Body hosts against DBL, SURBL, URIBL
- BIMI on the From domain

Domain age, suffix scoring, and subject-line advice are weaker signals. Broken links are useful and need HTTP fetches.

## Do not copy

A single spam score as the product. Public reports of other people's mail by default. AI copy rewriting, which some 2026 roundups attribute to paid MailGenius plans.
