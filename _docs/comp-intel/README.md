# Competitive intelligence

Notes on products that sell seed tests, blocklist monitoring, message diagnostics, or mailbox-provider reputation. Read 19 Dec 2026 against the live app and the vendor pages named on each file.

Open Deliverability currently does two jobs: public DNS blocklist checks, and IMAP seed placement. Most of the products below also diagnose why a message failed, watch DNS on the sending domain, and notify someone when a listing appears. Those are the gaps that matter. A longer list of obscure DNSBLs is not.

Start with [feature gaps](gaps.md) for the full inventory, then [features to add](features.md) for the build order. The competitor pages are the evidence.

## Where we are

- IP and domain monitors, groups, 30-minute sweeps, Check now, listing history, delist links.
- Catalog of 100 lists: 88 enabled, 12 keyed or off (SpamRATS, Invaluement, Abusix).
- Seed tests from four trigger addresses, IMAP placement, Gmail tabs, headers, a short text preview, and SPF/DKIM/DMARC from the inbound copy.
- Left out on purpose: alerts, billing, team invites, Gmail API, Microsoft Focused and Other, attachments, and the full body.

`TODO.md` already names Sender Score, Heatwave, rbldnsd, and Google Postmaster / SNDS.

## Competitors from the working notes

- [250ok / Validity](250ok.md)
- [SendForensics](sendforensics.md)
- [GlockApps](glockapps.md)
- [MailMonitor](mailmonitor.md)
- [MailGenius](mailgenius.md)
- [Mailook.ai](mailook.md)
- [BlacklistMaster](blacklistmaster.md)
- [SPF-Lookup.com](spf-lookup.md)
- [GreenArrow](greenarrow.md)
- [GMass](gmass.md)
- [Inbox Monster](inbox-monster.md)
- [Warmy](warmy.md)
- [Folderly](folderly.md)
- [Unspam](unspam.md)
- [Analyze.email](analyze-email.md)
- [HetrixTools](hetrixtools.md) (the notes said HelixTools)
- [MailReach](mailreach.md)
- [SpamSpike](spamspike.md)
- [Roundtrip.email](roundtrip.md)
- [Sender Audit](sender-audit.md) (was scanmy.email)
- [Misc lookups](misc.md)

## Also looked at

These were not on the original list. They still sell a job senders expect.

- [MXToolbox](mxtoolbox.md)
- [Mail-Tester](mail-tester.md)
- [AboutMy.email](aboutmy-email.md)
- [EmailGuard](emailguard.md)
- [Google Postmaster and Microsoft SNDS](postmaster-snds.md)

## Gap inventory

- [Feature gaps](gaps.md)

## How to read a competitor page

Each page says what the product sells, what it has that we do not, where we already match, and what we should refuse to copy. Vendor seed counts are their wording. Addresses, mailboxes, and providers are different units.
