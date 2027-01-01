# SPF-Lookup.com

- URL: [spf-record.com](https://www.spf-record.com/)
- Sample in the notes: [spf-lookup/send.cosmossport.gr?ip=149.72.171.32](https://www.spf-record.com/spf-lookup/send.cosmossport.gr?ip=149.72.171.32)
- Read: 19 Dec 2026, that sample lookup.

This is a DNS diagnostic, not a deliverability suite. You enter a domain and optionally an IP. It reads the SPF record live, walks includes, checks syntax, counts lookups, and says whether that IP is authorized.

The sample domain is a SendGrid include chain. The tool found `v=spf1 include:sendgrid.net ~all`, expanded the nested records, listed authorized ranges with ASN, and confirmed `149.72.171.32` sits in `149.72.0.0/16`. It also flagged that SPF is only one of eleven factors, and named DKIM, DMARC, TLS, MTA-STS, TLS-RPT, DANE, DNSBL, BIMI, DNSSEC, and CAA as the rest.

## What they have over us

- Standing SPF inspection with no message required.
- Include-chain expansion.
- Syntax errors.
- DNS lookup count against the RFC limit.
- Optional IP authorization against the record.
- A domain-security checklist beyond SPF.
- DNSBL status on the authorized ranges.

We only see SPF as a pass or fail on a seed copy, after mail has already been sent.

## Where we already match

Blocklist checks on a monitored IP. We do not evaluate SPF as DNS.

## Gaps that matter

A domain health check on every monitored domain: SPF present, syntax, lookup count, and whether the monitored sending IP is authorized. Show the raw record. Show the include chain. Recheck on the sweep, because a DNS change is how authentication breaks without anyone noticing.

The eleven-factor sidebar is a decent outline for a domain page: SPF, DKIM, DMARC, TLS, MTA-STS, TLS-RPT, DANE, DNSBL, BIMI, DNSSEC, CAA. Ship SPF, DMARC, BIMI, and MX first.

## Do not copy

The compliance-breach marketing. The lookup itself is the product.
