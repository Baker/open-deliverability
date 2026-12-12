# Open Deliverability

> Open source seed tests and blocklist checks

Open Deliverability is for people who send mail and want to see the result themselves. GlockApps will rent you a seed panel. MXToolbox will watch a blocklist for you. Both send a bill. This app does those two jobs on a server you run, with mailboxes you already have.

## Why run it yourself

- The seed panel is shared, and you operate it. Add a Gmail inbox, an Outlook inbox, or any IMAP mailbox. People using the app see the addresses they should mail. The passwords stay on the operator screen.
- Blocklist checks are plain DNS lookups against a seeded catalog of public IPv4, IPv6, and domain lists, including Spamhaus ZEN, SpamCop, Barracuda, PSBL, Spamhaus DBL, SURBL, and URIBL. URIBL is one query to `multi.uribl.com`: black, grey, and red are listings, and `127.0.0.1` is a blocked query, not a listing. SURBL is the same kind of query to `multi.surbl.org`, where the return code names DM, PH, MW, CT, ABUSE, and CR. A hit is listed. A miss is clean. A timeout stays an error on that list. The address is listed when any list says so, and clean when at least one list answered and none listed it.
- Every account gets four trigger addresses on your Inbound Parse domain. The owner, or an admin, can replace all four when they have been forwarded too many times. Mail already on its way to the old addresses does not start a test.
- The first person to register runs the panel. Everyone after that sees only their own monitors and tests.
- The stack is small on purpose. [Laravel Go](https://laravel.com/go/), Inertia, React, and SQLite. Fork it and change the catalog.

## What it does

**Blocklists.** Add an IP or a domain. The scheduler checks every monitor every 30 minutes, and you can check one monitor immediately. The dashboard shows what is listed, the recent results, and the return code when a list sent one.

**Seed tests.** Send one message to the published panel and to any of your four trigger addresses. [Inbound Parse](https://github.com/Baker/inboundparse) accepts the copy on the trigger domain and POSTs it here. IMAP then searches each panel inbox for that same message. Placement comes from the folder and, on Gmail, from the `X-GM-LABELS` header. The labels this app records are inbox, spam, promotions, social, and updates. The test page shows those placements, the headers, a short text preview, and SPF, DKIM, and DMARC from the inbound copy.

A message that has not arrived yet stays pending until the deadline. After that it is marked missing. If IMAP is still failing when the deadline hits, the placement is an error.

## Left out on purpose

Alerts, billing, and team invites. No Gmail API. Microsoft Focused and Other are out. The app keeps headers and a short preview, and it drops attachments and the full body.

## Run it locally

You need Go 1.27 or newer, Node, [pnpm](https://pnpm.io/installation), and the [Laravel CLI](https://laravel.com/go/docs/installation).

```bash
cp .env.example .env
laravel key:generate
laravel migrate
laravel dev:users
pnpm install
pnpm dev
```

Open http://localhost:8000. `laravel dev:users` creates two accounts, both with the password `password`:

| Email | What they can do |
| --- | --- |
| `admin@example.com` | Operator. Opens Inboxes and adds the seed mailboxes. |
| `user@example.com` | Regular account. Sees only their own monitors and tests. |

Add the seed inboxes from the Inboxes page while signed in as the operator. The steps are in [`_docs/seed-list-testing/loading-the-seed-list.md`](_docs/seed-list-testing/loading-the-seed-list.md).

`pnpm dev` starts the web server, the queue worker, the scheduler, and Vite. The queue polls IMAP. The scheduler runs the blocklist sweep.

Point Inbound Parse at `POST /api/webhooks/inbound-parse` with HTTP basic auth. Set these in `.env` before you send a test.

```
SEED_TRIGGER_DOMAIN=seed.yourdomain.com
WEBHOOK_USER=inbound
WEBHOOK_PASS=choose-a-long-secret
```

`SEED_TRIGGER_DOMAIN` has to be a domain Inbound Parse already receives. `SEED_POLL_DEADLINE_MINUTES` defaults to 30.

`laravel db:seed` also creates those two accounts, and it loads the blocklist catalog. Seed `blocklists` alone if you want your own signup to be the operator. The first account created through `/register` is that operator.

## Run it in Docker

```bash
docker compose up
```

The app container migrates, runs `dev:users`, and starts the same four processes as `pnpm dev`. Sign in as `admin@example.com` or `user@example.com`. Both passwords are `password`. Open http://localhost:8000.

The container still reads `.env` for the application key and the database. Compose sets `SEED_TRIGGER_DOMAIN` to `seed.localhost`. The webhook user is `inbound` and the password is `local-inbound`, unless `.env` already sets `WEBHOOK_USER` and `WEBHOOK_PASS`.

SMTP is on port 2525. Copy a trigger address from the seed list page, then send to it. Accounts this stack creates use `seed.localhost`. An account that already existed keeps the addresses it has.

```bash
swaks --server localhost:2525 --to <trigger>@seed.localhost --from you@example.com
```

That does not need a public MX. Mail from the internet still needs port 25 and DNS. IMAP inboxes stay real mailboxes. Add them from the Inboxes page. The steps are in [`_docs/seed-list-testing/loading-the-seed-list.md`](_docs/seed-list-testing/loading-the-seed-list.md).

Set `INBOUNDPARSE_CONTEXT` to a local checkout, such as `../inboundparse`, when Compose should build that directory instead of the GitHub repository.

## What it costs

DNSBL queries go to the public lists. Those need no API key. Invaluement, Abusix, and SpamRATS are in the catalog and turned off. Each needs the query zone from that vendor before you enable it. The steps are in [`_docs/README.md`](_docs/README.md).

Seed tests need real mailboxes. A Gmail or Outlook account with IMAP enabled, or a mailbox you own. You pay for those the same way you do today.

Inbound Parse is a separate project. Run it in front of the trigger domain.

## Contributing

Open an issue when a list, a folder, or a header looks wrong. Name the mailbox, the list, and what you expected the screen to show. Pull requests are welcome, especially for another public blocklist or a placement folder this app maps poorly.

There is no hosted version and no chat room. The repo is the project. Star it if you want the next sender to find a deliverability tool they can run themselves.

## Copyright

Copyright 2026 [Baker Assets LLC](https://baker-assets.com/). Released under the [MIT license](LICENSE.md).
