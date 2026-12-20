# HetrixTools

- URL: [hetrixtools.com/blacklists/](https://hetrixtools.com/blacklists/)
- Working notes said HelixTools. The product is HetrixTools.
- Read: 19 Dec 2026, monitored blacklist table.

HetrixTools publishes the live list of every blacklist it checks, on every plan including free. Each row has type, whether the zone answered, last test time, new listings in seven days, and a delist link.

On this read the table included our core zones plus SNDS, PhishTank, Validity, Talos, Invaluement, Abusix, and a long public tail. The busiest rows in seven days were UCEPROTECT Level 3 and Level 2, Spamhaus SBL and ZEN, SURBL, Microsoft SNDS Yellow, SPFBL, and Spamhaus DBL.

## What they have over us

- A public status table: is this list answering right now?
- Listed and delisted alerts.
- Ignore a list you do not trust.
- Microsoft SNDS Blocklist, Red, and Yellow as named rows.
- PhishTank as a domain feed.
- Validity as a domain list. That is Heatwave, already on `TODO.md`.
- Cisco Talos as a reputation lookup.
- Check frequency by plan, from 24 hours on free down to 2 hours on higher plans.
- Delist links on every row. We have those too.

Their table still queries Spamhaus SBL, XBL, PBL, and CBL beside ZEN. CBL showed 0 new listings in seven days. Those extra Spamhaus rows double-count ZEN.

## Where we already match

Most of the DNS zones. Delist links. IPv4 and domain monitors. We check every 30 minutes, which is more often than their free plan. We do not show zone health, SNDS, PhishTank, Validity, or Talos. We do not let a user ignore a list.

## Gaps that matter

Zone health. Ignore a list. Severity. SNDS. Heatwave. Alerts. A catalog page that says which lists are enabled and whether they answered.

Do not add SBL, XBL, PBL, or CBL as separate monitors.

## Do not copy

The 95-list marketing number, or UCEPROTECT Level 2 and 3 as if they were equal to Spamhaus. We already enable those UCEPROTECT rows. A mute or a severity flag would help more than another zone.
