# Misc lookups

Links from the working notes that are not full deliverability suites.

## APIVoid and IPVoid

- [apivoid.com/tools/ip-reputation-check](https://www.apivoid.com/tools/ip-reputation-check/)
- [ipvoid.com/ip-blacklist-check](https://www.ipvoid.com/ip-blacklist-check/)

One-shot IP reputation and blacklist pages. They mix DNSBLs with other threat feeds and a simple listed-or-clean UI. MXToolbox and HetrixTools do the same job with more monitoring around it.

We already run the DNSBL half on a schedule. A public unauthenticated checker would help people find the project. It is not a new data source.

## scanmy.email

- Old results URL in the notes: `scanmy.email/results-s6005b748`

The fetch dropped the connection on 19 Dec 2026. Scan My Email is now [Sender Audit](sender-audit.md). Read that page instead.

## KumoMTA subete

- URL in the notes: `subete.kumomta.com/r/f8b08f84bd0611f1a77d02fffb172f31`

That URL returned 404 on 19 Dec 2026. KumoMTA's public docs describe Authentication-Results headers and JSON log records, including parsed ARF feedback. They do not describe a public subete report.

If the saved link was a header dump, [AboutMy.email](aboutmy-email.md) is the public equivalent: authentication, MIME, links, unsubscribe, and a Gmail/Yahoo compliance summary.

KumoMTA is still relevant as a sending MTA. A later integration could ingest its delivery and feedback logs. That is an ESP/MTA project, not a competitor page.
