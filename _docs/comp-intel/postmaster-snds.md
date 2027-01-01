# Google Postmaster and Microsoft SNDS

These are not competitors. They are the reputation sources the commercial suites wrap.

- Google Postmaster Tools: Gmail's own domain and IP grades, spam rate, authentication, encryption, delivery errors, and Feedback-IDs.
- Microsoft SNDS: Outlook.com data for IP ranges you own, including filter status, trap hits, and complaint rate. JMRP is the related complaint feed.

`TODO.md` already lists GPT / SNDS access.

## What they have over us

DNSBLs and seed tests are proxies. Postmaster and SNDS are the mailbox provider talking.

GlockApps, Inbox Monster, Validity, MXToolbox, and SpamSpike all treat Postmaster as a first-class feed. BlacklistMaster, HetrixTools, Inbox Monster, and Validity do the same for SNDS. HetrixTools lists SNDS Blocklist, Red, and Yellow as rows next to DNSBLs. On 19 Dec 2026 their panel showed 800 new SNDS Yellow listings in seven days.

SpamSpike's whole product is Postmaster plus an ESP join. Klaviyo can show a near-zero complaint rate while Postmaster shows 0.3%, because Gmail does not send the complaint back.

## Where we already match

We see Gmail placement on our own seeds. That is a sample of test mailboxes with no engagement history. It is not Gmail's spam rate for the sender's real mail.

## Gaps that matter

Connect Postmaster for domains the operator verifies. Store daily spam rate, reputation, authentication, and Feedback-IDs. Connect SNDS for IP ranges the operator owns. Show those next to listings and placement.

Volume floors are real. Google withholds Postmaster data below its own bar. SNDS requires range ownership.

## Do not copy

A wrapper that hides Google's or Microsoft's own labels. Show their grades. Add our listings and placement beside them.
