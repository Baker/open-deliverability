# Features to add

Status as of Dec 31, 2026: struck items are closed by the linked PR (draft PRs await merge).

This is the build list. The full inventory is in [feature gaps](gaps.md). The app already watches public blocklists and records where a seed copy landed. The next work is diagnosis, alerts, and the reputation sources DNS cannot see.

Do not start by adding more obscure DNSBLs. The catalog already covers the lists that move Gmail, Microsoft, and Yahoo, plus a long tail. HetrixTools still publishes dead or redundant zones such as CBL and the Spamhaus component lists. Copying that table would make a clean IP look listed.

## Now

These fit the current monitors and seed tests. Most of the data is already on the webhook or one DNS lookup away.

### Listing alerts

Every monitor product in this folder treats a new listing as something that should reach a person. HetrixTools, BlacklistMaster, 250ok, GlockApps, and MXToolbox all do this. Our sweep runs every 30 minutes and then waits for someone to open the dashboard.

Ship email on new list and on delist, ~~scoped to a monitor or a group~~ ([#46](https://github.com/Baker/open-deliverability/pull/46)). Add a webhook next. Slack can wait. (partly: [#28](https://github.com/Baker/open-deliverability/pull/28), [#32](https://github.com/Baker/open-deliverability/pull/32), [#46](https://github.com/Baker/open-deliverability/pull/46))

This reopens a README exception. Alerts were left out on purpose. A blocklist monitor without a notification is a log.

### Seed test diagnosis

The seed page answers where the copy landed. GlockApps, MailGenius, Unspam, Mailook, AboutMy.email, and Sender Audit also answer why a filter might have disliked the message.

Inbound Parse already posts HTML, headers, and authentication results. The app keeps a 2,000-character text preview and drops the HTML. Use what is already on the webhook:

- Sending IP, reverse DNS, and HELO (partly: [#43](https://github.com/Baker/open-deliverability/pull/43))
- ~~SPF and DKIM alignment with the From domain~~ ([#33](https://github.com/Baker/open-deliverability/pull/33))
- ~~List-Unsubscribe and List-Unsubscribe-Post~~ ([#47](https://github.com/Baker/open-deliverability/pull/47))
- Message size, with a Gmail clipping warning around 102 KB
- ~~Hosts extracted from links in the text and HTML~~ ([#40](https://github.com/Baker/open-deliverability/pull/40))

Keep dropping attachments. Keep dropping the stored full body if we still want that. The checks can run on the inbound copy without keeping it forever.

### ~~Link blocklist pass~~ ([#41](https://github.com/Baker/open-deliverability/pull/41))

~~A clean sending domain can still fail because a tracker or short link is on Spamhaus DBL, SURBL, or URIBL. GlockApps documents this as the link checker. Inbox Monster scans content links. After a seed test, query each extracted host against the domain catalog and show hits on the test page.~~

### Domain DNS health

SPF-Lookup, MXToolbox, Folderly Lens, EmailGuard, and Sender Audit start here. A listed IP is often a symptom. On each monitored domain, check MX, SPF (including the 10-lookup limit), DMARC policy, and BIMI. Optional DKIM if the operator supplies a selector. Recheck on the same 30-minute sweep as the blocklists. (partly: [#39](https://github.com/Baker/open-deliverability/pull/39), [#44](https://github.com/Baker/open-deliverability/pull/44), [#48](https://github.com/Baker/open-deliverability/pull/48))

SPF-Lookup's useful trick is testing a specific sending IP against the record, including the include chain. Attach that to a domain monitor when the operator also has the IP.

### ~~PTR on monitored IPs~~ ([#42](https://github.com/Baker/open-deliverability/pull/42))

~~MailGenius, Unspam, Mailook, and GlockApps treat missing or mismatched reverse DNS as a delivery fault. Store the PTR, flag a missing name, and flag a name that does not forward-confirm. Show it on the IP page.~~

### Placement summary

The dashboard lists seed tests by subject. Competitors lead with inbox, spam, and missing rates, split by provider. Show those rates on the test and on the dashboard, and keep a short history so a slow slide is visible. (partly: [#29](https://github.com/Baker/open-deliverability/pull/29))

## Next

Still in scope. More work, or an external account the operator has to own.

### Google Postmaster

Gmail spam rate, authentication, and Feedback-IDs are the grade that throttles bulk mail. GlockApps, Inbox Monster, and Validity wrap Postmaster. SpamSpike exists because Postmaster names the send and Klaviyo does not. Already on `TODO.md`. Needs a Google Cloud project, domain verification, and enough Gmail volume for Google to publish.

### Microsoft SNDS

BlacklistMaster and HetrixTools treat SNDS color and trap hits as reputation, separate from DNSBLs. Inbox Monster and Validity do the same. Already on `TODO.md`. The operator must own the IP range and get SNDS access.

### Shareable seed reports

GlockApps, Mailook, and MailReach all share a public link. Useful when someone else has to debug the send. Token URL, expiry, no mailbox passwords.

### CIDR monitors

BlacklistMaster adds a range and watches every address. Dedicated IP pools are ranges. Cap the prefix. A /16 on a 30-minute sweep is a different product.

### Ignore a list

HetrixTools lets a user drop lists they do not trust. We currently enable UCEPROTECT Level 2 and Level 3, which list neighbors and ASNs. A per-team mute, plus a severity flag so Spamhaus stays loud, would make the catalog usable.

### ~~Zone health~~ ([#45](https://github.com/Baker/open-deliverability/pull/45))

~~HetrixTools publishes whether each list answered its test entry. A dead zone currently looks like a timeout on every monitor. Look up each list's documented test address on a schedule and mark the list, not the IP.~~

### SpamAssassin or Rspamd

Mail-Tester, Unspam, Sender Audit, Roundtrip, and GlockApps run a real filter. Placement without a score leaves content faults unexplained. Optional, off unless the operator installs the daemon.

### Results API

GlockApps and Unspam let a sender pull placement without opening the UI. Read-only tokens. Do not expose IMAP secrets.

### Heatwave and rbldnsd

Already on `TODO.md`. Heatwave is the Validity domain list HetrixTools monitors. rbldnsd is how some operators host a private or mirrored zone. Heatwave is keyed. rbldnsd is a deployment option for the checker we already have.

### Microsoft Focused and Other

Unspam reports Outlook focused versus other. The README currently leaves Focused and Other out. Revisit if Outlook seeds are on the panel.

## Later, or a sibling project

### DMARC aggregate collector

GlockApps, SendForensics, Sender Audit, EmailGuard, dmarcian, and EasyDMARC sell this. A `rua` address on the same inbound domain as the seed triggers, XML parsing, and a list of sending sources. Strong project. Separate from seed tests.

### TLS-RPT and MTA-STS

Sender Audit and SPF-Lookup's security checklist include these. Useful on a domain health page. Lower urgency than SPF and DMARC.

### Scheduled seed tests

Warmy Auto-Test, Unspam, and GlockApps automatic tests. This app does not send mail. Scheduling means SMTP credentials or an ESP integration.

### ESP auto-seed

Inbox Monster, Validity, and GreenArrow inject seeds into a live campaign. High value for a hosted product. Heavy for a self-hosted panel.

### Weighted placement

Inbox Monster, GreenArrow, and Validity weight results by the sender's list mix. Worth it after placement history exists. Needs the mix.

### Public free tools

MXToolbox, Sender Audit, MailGenius, and SPF-Lookup grow from unauthenticated lookups. For an open-source repo, a public SPF, DMARC, PTR, and blocklist page is how strangers find the project. Needs abuse limits.

### Postmaster join

SpamSpike's idea without the Klaviyo lock-in: store Feedback-IDs from Postmaster next to seed tests and campaign headers, so a spam-rate spike can name a send.

## Skip

- **Warm-up networks.** Warmy, Folderly, and MailReach. That product sends mail and builds a peer network.
- **List verification.** Validity BriteVerify, EmailGuard, Unspam. Different job.
- **Client rendering.** Litmus, Email on Acid, Unspam previews, Inbox Monster creative suite. Different engineering problem.
- **A 0 to 100 marketing score.** MailGenius and Unspam sell points for domain suffix and subject-line gappiness. Show the failing check. The people this app is for want the folder, the list, and the record.
- **Copying every HetrixTools row.** CBL, Spamhaus SBL/XBL/PBL, and pay-to-delist lists add noise.

## Sequence

1. ~~Listing alerts.~~ ([#28](https://github.com/Baker/open-deliverability/pull/28), [#32](https://github.com/Baker/open-deliverability/pull/32))
2. Make a seed test explain itself, including link checks. (partly: [#33](https://github.com/Baker/open-deliverability/pull/33), [#40](https://github.com/Baker/open-deliverability/pull/40), [#41](https://github.com/Baker/open-deliverability/pull/41), [#43](https://github.com/Baker/open-deliverability/pull/43), [#47](https://github.com/Baker/open-deliverability/pull/47))
3. Watch DNS on monitored domains and PTR on IPs. (partly: [#39](https://github.com/Baker/open-deliverability/pull/39), [#42](https://github.com/Baker/open-deliverability/pull/42), [#44](https://github.com/Baker/open-deliverability/pull/44), [#48](https://github.com/Baker/open-deliverability/pull/48))
4. Postmaster and SNDS.
5. Share links, API, optional SpamAssassin.

The current advantage is mailboxes the operator already owns, lists anyone can query, and a server they run. Keep that. Steal the diagnosis and the alarm.
