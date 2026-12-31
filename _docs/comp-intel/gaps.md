# Feature gaps

This is the inventory. [Features to add](features.md) is the build order. The competitor pages are the evidence. Read 19 Dec 2026 against the live app.

A gap is something a sender can do in one of these products that they cannot do here. Partial means we hold some of the data and do not show the check. Skip means the gap is real and we should still leave it.

Vendor seed counts are their wording. Addresses, mailboxes, and providers are different units.

## What we already ship

These are not gaps. They are the baseline.

| Capability | What we have |
| --- | --- |
| IP monitors | One address at a time, IPv4 and IPv6, label, groups, Check now |
| Domain monitors | One domain at a time, label, groups, Check now |
| Blocklist sweep | Every 30 minutes, plus Check now |
| Catalog | 100 lists, 88 enabled, 12 keyed or off |
| Listing history | One row per stretch on a list, with delist links |
| Return codes | Stored, and decoded for SURBL, URIBL, Mailspike, Hostkarma, Sender Score, Abusix |
| Groups | Named groups of IPs and domains |
| Seed panel | Operator-owned IMAP inboxes, any provider the operator can add |
| Trigger addresses | Four per account, rotatable, CSV of the published list |
| Placement | Inbox, spam, promotions, social, updates, missing, pending, error |
| Gmail tabs | From folder and `X-GM-LABELS` |
| Seed test page | Per-inbox folder, headers, 2,000-character text preview |
| Authentication on a copy | SPF, DKIM, DKIM2, DMARC from Inbound Parse |
| Accounts | Register, login, first user is operator, later users see only their own data |

## How wide the gaps are

| Status | Meaning |
| --- | --- |
| Missing | We do not collect it and we do not show it |
| Partial | We have some of the data, or we show a weaker version |
| Ahead | We already do this better than most of the set |
| Skip | They have it. We should not chase it |

## Alerts

We have no alert of any kind. The README leaves alerts out on purpose. Every monitor product in this folder treats a listing as something that should reach a person.

| Gap | Us | Who has it | Status |
| --- | --- | --- | --- |
| ~~Alert on new listing~~ ([#28](https://github.com/Baker/open-deliverability/pull/28), [#32](https://github.com/Baker/open-deliverability/pull/32)) | Dashboard only | HetrixTools, BlacklistMaster, 250ok, GlockApps, MXToolbox, EmailGuard, Sender Audit, Inbox Monster | Missing |
| ~~Alert on delist~~ ([#28](https://github.com/Baker/open-deliverability/pull/28), [#32](https://github.com/Baker/open-deliverability/pull/32)) | None | HetrixTools, BlacklistMaster | Missing |
| Alert on placement drop | None | 250ok, GlockApps, Folderly Pulse, Warmy, Inbox Monster, Unspam scheduled tests | Missing |
| Alert on DNS change | None | GlockApps, Sender Audit, Validity | Missing |
| Alert on rDNS change or missing PTR | None | 250ok, Validity | Missing |
| Alert on DMARC policy or failure | None | 250ok, SendForensics, Validity | Missing |
| Alert on spam-trap threshold | None | 250ok, Inbox Monster | Missing |
| Alert on Postmaster spam-rate spike | None | GlockApps, SpamSpike, Inbox Monster | Missing |
| ~~Email as a channel~~ ([#32](https://github.com/Baker/open-deliverability/pull/32)) | None | Almost every paid monitor | Missing |
| Webhook | Inbound Parse only, inbound | 250ok, SendForensics, GlockApps, MailReach, Roundtrip | Missing |
| Slack, Teams, PagerDuty, SMS | None | 250ok, Inbox Monster, Folderly, GlockApps, Roundtrip | Missing |
| Alert builder: category, objects, destination | None | 250ok notes | Missing |
| Test-run an alert | None | 250ok notes | Missing |
| Daily or weekly digest | None | BlacklistMaster | Missing |
| Shared alert mailbox, not only the account owner | None | Sender Audit | Missing |
| Severity so Spamhaus pages louder than UCEPROTECT | None | BlacklistMaster, Inbox Monster | Missing |

## Blocklist monitoring

The checker itself is in good shape. The gaps are around the checker: ranges, health, mute, severity, and feeds that are not DNS.

| Gap | Us | Who has it | Status |
| --- | --- | --- | --- |
| Scheduled IP and domain checks | 30 minutes | HetrixTools free is 24 hours; paid is faster | Ahead |
| Delist links | Yes | HetrixTools, BlacklistMaster, EmailGuard | Ahead |
| Listing history | Yes | Inbox Monster days-listed ticker | Partial |
| Live activity ticker of listing changes | Recent checks on the dashboard | Inbox Monster | Partial |
| CIDR or first-to-last IP range | One IP | BlacklistMaster | Missing |
| rDNS auto-label on the monitor | Manual label | BlacklistMaster | Missing |
| Ignore or mute a list | Catalog is global | HetrixTools | Missing |
| Per-list severity | Listed is listed | BlacklistMaster, Inbox Monster | Missing |
| ~~Zone health: did the list answer its test entry~~ ([#45](https://github.com/Baker/open-deliverability/pull/45)) | Timeout on the monitor | HetrixTools | Missing |
| Public catalog of which lists are checked | Admin page, operator only | HetrixTools | Partial |
| Keyed lists | Invaluement, Abusix, SpamRATS, off until keyed | GlockApps, HetrixTools, Mailook | Partial |
| Heatwave / Validity domain list | TODO | HetrixTools, Validity | Missing |
| Sender Score as a numeric trend | Blocklist bit flags only | Validity, Sender Audit | Partial |
| Microsoft SNDS as a named feed | None | HetrixTools, BlacklistMaster, Inbox Monster, Validity | Missing |
| PhishTank or URLhaus on domains and links | None | HetrixTools, Mailook | Missing |
| Cisco Talos reputation | None | HetrixTools | Missing |
| AbuseIPDB | None | Sender Audit | Missing |
| ~~Content-link blocklist scan~~ ([#41](https://github.com/Baker/open-deliverability/pull/41)) | Domain monitors only, not body links | GlockApps, Inbox Monster, MailGenius, Unspam | Missing |
| Spamhaus called out separately | Same row style as every other list | Inbox Monster | Missing |
| Drill-down reports across a fleet | Groups, no summary report | BlacklistMaster | Missing |
| Check frequency the user can set | Fixed 30 minutes | HetrixTools by plan | Missing |

Do not close the catalog gap by adding Spamhaus SBL, XBL, PBL, or CBL. ZEN already covers those.

## Seed placement

We record where a copy landed. We do not report it the way the placement products do, and we do not run the panel the way a hosted seed network does.

| Gap | Us | Who has it | Status |
| --- | --- | --- | --- |
| Per-inbox folder | Yes | GlockApps, GMass, Warmy, MailReach | Ahead on operator-owned IMAP |
| Gmail tabs | Promotions, social, updates | GlockApps, GMass, Inbox Monster, Warmy | Ahead of tools that only say inbox or spam |
| Outlook Focused vs Other | Left out on purpose | Unspam | Missing |
| ~~Missing / unreceived as a rate~~ ([#29](https://github.com/Baker/open-deliverability/pull/29)) | Per-inbox status after deadline | Warmy, GlockApps, Inbox Monster | Partial |
| ~~Placement percentage, overall and by provider~~ ([#29](https://github.com/Baker/open-deliverability/pull/29)) | Counts on the dashboard, no rate | Warmy, GlockApps, Inbox Monster, Validity | Missing |
| ~~Provider split~~ ([#29](https://github.com/Baker/open-deliverability/pull/29)) | Provider name on the inbox row | All placement products | Partial |
| Placement trend over time | List of tests | Inbox Monster, Validity, Folderly Pulse, Warmy | Missing |
| Weighted placement by list mix | None | Inbox Monster, GreenArrow, Validity | Missing |
| Live placement as mail arrives | Poll until deadline | GMass | Partial |
| Delivery time per inbox | IMAP internal date in metadata | Warmy | Partial |
| ~~Sending IP on the seed test~~ ([#43](https://github.com/Baker/open-deliverability/pull/43)) | None | Warmy, GlockApps, AboutMy.email | Missing |
| Placement next to the sending IP | None | GlockApps IP analytics | Missing |
| Mailbox age and type on the seed row | Provider and address | MailReach | Missing |
| Corporate filter mailboxes | Only if the operator adds one | GreenArrow, GMass, Validity | Partial |
| Large rented seed network | Operator panel, size depends on inboxes added | GlockApps 115+, MailMonitor 400+, Inbox Monster 90 systems, Validity 90+ | Missing as a hosted farm. Skip renting one |
| Custom seed: any address on the panel | Yes, operator adds IMAP | GlockApps enterprise | Ahead |
| One proxy address instead of pasting the list | Four triggers plus the panel | GlockApps smart tests | Missing |
| Auto-seed a live campaign | User pastes addresses | Inbox Monster, Validity, GreenArrow, GlockApps | Missing |
| Scheduled or automatic retest | Manual send | Warmy, Unspam, GlockApps, MailReach, EmailGuard | Missing |
| Placement threshold flag, e.g. under 80% inbox | None | Warmy, 250ok | Missing |
| B2B filter coverage as a product claim | Depends on operator inboxes | GreenArrow | Partial |

## Message diagnosis

This is the widest gap. The seed page answers where the copy landed. The testers answer why a filter might have disliked it. Inbound Parse already posts HTML, headers, and authentication results. We keep a text preview and drop the HTML.

| Gap | Us | Who has it | Status |
| --- | --- | --- | --- |
| SPF / DKIM / DMARC pass or fail on the copy | Yes | Everyone who receives a message | Partial |
| ~~SPF include chain, lookup count, syntax~~ ([#44](https://github.com/Baker/open-deliverability/pull/44)) | None | SPF-Lookup, Mailook, Unspam, Sender Audit | Missing |
| ~~DKIM selector, domain, alignment with From~~ ([#33](https://github.com/Baker/open-deliverability/pull/33)) | Pass/fail only | GlockApps, MailGenius, Unspam, AboutMy.email | Missing |
| DMARC policy tag, not only pass/fail (partly: [#48](https://github.com/Baker/open-deliverability/pull/48)) | Pass/fail only | Unspam, Mailook, Sender Audit | Missing |
| ~~DMARC alignment~~ ([#33](https://github.com/Baker/open-deliverability/pull/33)) | None | MailGenius, Unspam, Sender Audit | Missing |
| BIMI record, certificate, image | None | MailGenius, Unspam, AboutMy.email, Sender Audit | Missing |
| ~~Sending IP~~ ([#43](https://github.com/Baker/open-deliverability/pull/43)) | None | AboutMy.email, Warmy, GlockApps | Missing |
| ~~Reverse DNS and forward-confirm~~ ([#42](https://github.com/Baker/open-deliverability/pull/42), [#43](https://github.com/Baker/open-deliverability/pull/43)) | None | MailGenius, Unspam, Mailook, GlockApps, Folderly Lens | Missing |
| HELO / EHLO and alignment with rDNS | None | MailGenius, Unspam, GlockApps | Missing |
| SMTP session | None | AboutMy.email | Missing |
| TLS on delivery | None | AboutMy.email, Sender Audit, Roundtrip | Missing |
| IPv6 on delivery | None | AboutMy.email | Missing |
| ~~List-Unsubscribe~~ ([#47](https://github.com/Baker/open-deliverability/pull/47)) | Headers stored, not checked | MailGenius, Unspam, Mailook, AboutMy.email, Sender Audit | Partial |
| ~~List-Unsubscribe-Post one-click~~ ([#47](https://github.com/Baker/open-deliverability/pull/47)) | Headers stored, not checked | AboutMy.email, Sender Audit, Unspam | Partial |
| List-Id | Headers stored, not checked | AboutMy.email | Partial |
| Body unsubscribe link | None | AboutMy.email | Missing |
| Message size and Gmail 102 KB clipping | Size on the placement row | AboutMy.email, Roundtrip | Partial |
| ~~Links extracted by host~~ ([#40](https://github.com/Baker/open-deliverability/pull/40)) | None | AboutMy.email, GlockApps, Unspam | Missing |
| ~~Link hosts aligned with From~~ ([#40](https://github.com/Baker/open-deliverability/pull/40)) | None | AboutMy.email | Missing |
| Broken links | None | MailGenius, Unspam | Missing |
| Short URLs | None | MailGenius, Unspam | Missing |
| ~~Body links on URI blocklists~~ ([#41](https://github.com/Baker/open-deliverability/pull/41)) | None | GlockApps, MailGenius, Unspam, Inbox Monster | Missing |
| Images by host, size, geometry, alt text | None | AboutMy.email, Analyze.email | Missing |
| HTML body practices, text-to-image ratio | HTML dropped | MailGenius, Unspam | Missing |
| MIME structure | None | AboutMy.email | Missing |
| Raw payload | Dropped | AboutMy.email | Missing |
| Headers pretty-printed and RFC 2047 decoded | Raw header dump | AboutMy.email | Partial |
| SpamAssassin | None | GlockApps, Mail-Tester, Unspam, Mailook, Sender Audit, Roundtrip | Missing |
| Rspamd | None | Sender Audit, Roundtrip | Missing |
| Other filters: Barracuda, EOP, Proofpoint | None | GlockApps | Missing |
| Domain age | None | MailGenius, Unspam, Mailook | Missing |
| Domain suffix score | None | MailGenius, Unspam | Missing |
| Subject line rules | Subject stored, not scored | MailGenius, Unspam | Partial |
| SSL on sending host or linked hosts | None | Analyze.email | Missing |
| Google / Yahoo bulk-sender checklist | None | AboutMy.email, Sender Audit | Missing |
| Ordered findings, biggest impact first | None | Unspam | Missing |
| A single score | None | Mail-Tester, Unspam, Mailook, MailReach, Sender Audit | Missing. Skip the marketing score. Keep named checks |
| Content word or phrase flags | None | SendForensics, EmailGuard | Missing |
| Accessibility of the HTML | None | Unspam | Missing |
| Readability | None | Sender Audit | Missing |

## Domain and IP health

We watch blocklists on a domain. We do not watch the DNS that mailbox providers actually check. SPF-Lookup, MXToolbox, Folderly Lens, EmailGuard, and Sender Audit start here.

| Gap | Us | Who has it | Status |
| --- | --- | --- | --- |
| ~~MX records~~ ([#39](https://github.com/Baker/open-deliverability/pull/39)) | None | MXToolbox, Sender Audit | Missing |
| ~~SPF standing check, no message required~~ ([#44](https://github.com/Baker/open-deliverability/pull/44)) | None | SPF-Lookup, MXToolbox, EmailGuard, Sender Audit | Missing |
| SPF: is this sending IP authorized (partly: [#44](https://github.com/Baker/open-deliverability/pull/44)) | None | SPF-Lookup | Missing |
| DKIM selector lookup | None | MXToolbox, EmailGuard, Sender Audit | Missing |
| ~~DMARC record and policy~~ ([#48](https://github.com/Baker/open-deliverability/pull/48)) | None | MXToolbox, EmailGuard, Sender Audit, GlockApps | Missing |
| BIMI standing check | None | MXToolbox, Sender Audit | Missing |
| MTA-STS | None | SPF-Lookup sidebar, Sender Audit | Missing |
| TLS-RPT | None | Sender Audit, Roundtrip | Missing |
| DANE / TLSA | None | SPF-Lookup sidebar, Sender Audit | Missing |
| DNSSEC | None | Sender Audit, SPF-Lookup sidebar | Missing |
| CAA | None | SPF-Lookup sidebar | Missing |
| ~~PTR on a monitored IP~~ ([#42](https://github.com/Baker/open-deliverability/pull/42)) | None | MailGenius, Folderly Lens, MXToolbox | Missing |
| SMTP connect, open relay, banner, timing | None | MXToolbox | Missing |
| DNS drift: record changed since last check | None | Sender Audit, Roundtrip, GlockApps | Missing |
| Record generators: SPF, DMARC | None | Sender Audit, Warmy, EmailGuard | Missing |
| Public no-login lookup pages | Login required | MXToolbox, SPF-Lookup, Sender Audit, MailGenius | Missing |
| Domain ownership proof before monitoring | None | Sender Audit / old scanmy.email | Missing |

## Reputation sources DNS cannot see

Seed placement is a sample. Blocklists are a proxy. These feeds are the mailbox provider or a private network talking.

| Gap | Us | Who has it | Status |
| --- | --- | --- | --- |
| Google Postmaster spam rate, reputation, auth, encryption | None | GlockApps, Inbox Monster, Validity, MXToolbox, SpamSpike | Missing |
| Postmaster Feedback-IDs mapped to a send | None | SpamSpike | Missing |
| Microsoft SNDS color, traps, complaints | None | BlacklistMaster, HetrixTools, Inbox Monster, Validity | Missing |
| Microsoft JMRP / complaint loops | None | Validity, MXToolbox | Missing |
| Yahoo / AOL feedback loops | None | Validity | Missing |
| Signal Spam | None | Validity | Missing |
| Spam-trap hits by type: pristine, recycled, typo, SNDS | Sender Score flags include pristine | Inbox Monster, Validity, 250ok | Partial |
| Complaint rate against Gmail and Microsoft thresholds | None | Inbox Monster | Missing |
| Provider throttling signals | None | Validity | Missing |
| Pre-send check combining traps, reputation, and auth | None | Validity | Missing |

Postmaster and SNDS are already on `TODO.md`.

## DMARC and TLS reports

A seed copy shows whether that one message passed. Aggregate reports show who is sending as the domain all week.

| Gap | Us | Who has it | Status |
| --- | --- | --- | --- |
| Receive and parse DMARC aggregate XML | None | GlockApps, SendForensics, Sender Audit, EmailGuard, Unspam custom, Folderly pilot | Missing |
| Sending sources: authorized, misaligned, unknown | None | Sender Audit, EmailGuard | Missing |
| Subdomain discovery | None | SendForensics | Missing |
| Parked or non-sending domain policy | None | SendForensics | Missing |
| TLS-RPT report collection | None | Sender Audit, Roundtrip | Missing |
| DMARC volume history | None | EmailGuard, Sender Audit, GlockApps | Missing |

## Workflow, sharing, and access

| Gap | Us | Who has it | Status |
| --- | --- | --- | --- |
| Shareable report URL | Signed-in only | GlockApps, Mailook, MailReach, MailGenius, Unspam | Missing |
| PDF export | None | GlockApps, Sender Audit | Missing |
| White label | None | GlockApps | Missing |
| Results API | Version endpoint only | GlockApps, Unspam, EmailGuard, MXToolbox, MailReach, Sender Audit | Missing |
| MCP connector | None | GlockApps, Unspam, EmailGuard | Missing |
| ESP integrations | None | GlockApps, Inbox Monster, Validity, GreenArrow | Missing |
| Mailbox SMTP connect to send the test | User sends by hand | GlockApps, Warmy | Missing |
| Team invites, roles, SSO | Left out on purpose | SendForensics, Sender Audit, Validity | Missing |
| Multi-client or agency workspaces | Groups only | Sender Audit, Inbox Monster, EmailGuard | Partial |
| History window measured in months or years | SQLite, no stated retention UI | Validity 30 days to 18 months, Unspam 14 days free | Partial |
| Public free test with no account | Account required | MailGenius, Mail-Tester, Warmy, Unspam, Sender Audit, GMass, AboutMy.email | Missing |
| Header analyzer without a seed poll | None | Warmy, Sender Audit | Missing |

## Reporting and UI

| Gap | Us | Who has it | Status |
| --- | --- | --- | --- |
| Dashboard of listed monitors and recent tests | Yes | Most products | Partial |
| Placement rates on the dashboard (partly: [#29](https://github.com/Baker/open-deliverability/pull/29)) | Counts, not rates | Inbox Monster, Warmy, Validity | Missing |
| Domain and IP trend charts | History tables | Inbox Monster notes, Validity | Missing |
| Campaign analysis: auth, content, lists, placement on one send | Placement and auth only | Inbox Monster, GlockApps | Partial |
| Custom dashboards | None | Inbox Monster, Validity | Missing |
| Benchmarks against other senders | None | Validity community health | Missing |
| AI summary of the report | None | Warmy, Inbox Monster, Unspam | Missing. Skip for now |

## Adjacent products

These are real gaps. They are also different products.

| Gap | Who has it | Why skip |
| --- | --- | --- |
| Warm-up network | Warmy, Folderly, MailReach | Sends mail and builds a peer network |
| List verification | Validity BriteVerify, EmailGuard, Unspam | Different job |
| Client rendering and dark mode | Litmus, Unspam, SendForensics, Sender Audit, Inbox Monster, Folderly Mirror | Different engineering problem |
| HTML heatmap | Unspam | Creative QA |
| Competitive intel on other brands' mail | Inbox Monster research, Validity | Different buyer |
| SMS deliverability | Inbox Monster | Different channel |
| MTA telemetry: queues, disk, fail2ban | Roundtrip | Ops product |
| Round-trip delivery probes every 15 minutes | Roundtrip | Ops product |
| Post-quantum TLS on MX | Roundtrip | Niche |
| Website uptime monitor | GlockApps | Unrelated |
| Domain masking proxy and hosted redirects | EmailGuard | Cold-email infrastructure |
| AI copy rewrite or draft | MailGenius roundups, Folderly AI | Not measurement |
| Consulting and remediation retainers | MailMonitor, Inbox Monster, Validity | Services |
| Certification programs | Validity | Enterprise contract |

## Coverage by competitor

What each product has that we do not. A blank is not a claim that they lack it. It means the page we read did not sell that job.

| Product | Alerts | Placement reporting | Message diagnosis | DNS health | Postmaster / SNDS | DMARC reports | Share / API |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 250ok / Validity | Yes | Trends, weights, traps | Pre-send check | Auth monitoring | Yes | Auth alerts | API, SSO |
| SendForensics | Yes | Yes | Content | DMARC | Dashboard | Yes | Integrations |
| GlockApps | Yes | Rates, missing, IP split | Filters, links, rDNS | Record monitors | Yes | Yes | Share, API, MCP |
| MailMonitor | Unstated | Large panel | Unstated | Unstated | Unstated | Unstated | Unstated |
| MailGenius | Paid | Claimed | Full checklist | Auth checks | No | BIMI guide | Public test |
| Mailook | No | Coming soon | Score and checklist | Auth, rDNS, age | No | Policy check | Share |
| BlacklistMaster | Yes | No | No | rDNS label | SNDS | No | Reports |
| SPF-Lookup | No | No | No | SPF in depth | No | No | Public lookup |
| GreenArrow | Unstated | Weights, B2B | No | No | No | No | MTA integrate |
| GMass | No | Live panel | Tips only | Analyzer link | No | No | Public panel |
| Inbox Monster | Yes | Weights, trends | Score, links | No | Yes | Yes | Share |
| Warmy | Paid | Rates, unreceived | Header analyzer | Generators | No | No | Free test |
| Folderly | Pulse | Insights | Flash | Lens | No | Pilot | Unstated |
| Unspam | Scheduled | 10 boxes, Focused | Best public checklist | In the test | No | Custom | API, MCP |
| Analyze.email | No | No | SSL, images, config | In the test | No | No | One address |
| HetrixTools | Yes | No | No | No | SNDS | No | Public list table |
| MailReach | Slack, webhook | Score from folders | Paid tester | In the test | No | No | Share, API |
| SpamSpike | Yes | No | No | No | Postmaster | No | AI query |
| Roundtrip | Yes | Probes, not seeds | Dual filters, clip | DMARC, TLS-RPT | No | Yes | Public test |
| Sender Audit | Yes | Paid seeds | 40+ checks | 11 free tools | Sender Score | Yes | Public tools, API |
| MXToolbox | Paid | Paid, narrow | Free test | SuperTool | Delivery Center | Delivery Center | Public lookups, API |
| Mail-Tester | No | No | Score out of 10 | In the test | No | No | Public test |
| AboutMy.email | No | No | Best header spec | In the test | No | BIMI | Public test |
| EmailGuard | Yes | Yes | 162 points | Connect and generate | No | Yes | API, CLI, MCP |

## Gaps we should close, in order

1. ~~Listing and delist alerts.~~ ([#28](https://github.com/Baker/open-deliverability/pull/28), [#32](https://github.com/Baker/open-deliverability/pull/32))
2. Seed test diagnosis: sending path, alignment, unsubscribe, size, links. (partly: [#33](https://github.com/Baker/open-deliverability/pull/33), [#40](https://github.com/Baker/open-deliverability/pull/40), [#41](https://github.com/Baker/open-deliverability/pull/41), [#43](https://github.com/Baker/open-deliverability/pull/43), [#47](https://github.com/Baker/open-deliverability/pull/47))
3. ~~Body-link blocklist pass.~~ ([#41](https://github.com/Baker/open-deliverability/pull/41))
4. Domain DNS health and PTR. (partly: [#39](https://github.com/Baker/open-deliverability/pull/39), [#42](https://github.com/Baker/open-deliverability/pull/42), [#44](https://github.com/Baker/open-deliverability/pull/44), [#48](https://github.com/Baker/open-deliverability/pull/48))
5. Placement rates, provider split, and a short trend. (partly: [#29](https://github.com/Baker/open-deliverability/pull/29))
6. Postmaster and SNDS.
7. Share links and a read-only API.
8. Zone health, mute, and severity on the catalog. (partly: [#45](https://github.com/Baker/open-deliverability/pull/45))
9. Optional SpamAssassin or Rspamd.
10. DMARC aggregate collector as a sibling project.

The rest of the inventory is real. It is not the next commit.
