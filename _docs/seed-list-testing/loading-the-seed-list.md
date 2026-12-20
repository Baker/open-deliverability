# Load the seed list

The seed list a customer sees is two different sets of addresses, stored in two tables.

The panel is the shared IMAP mailboxes you operate: Gmail, Outlook, and any other inbox you add. Those rows live in `seed_inboxes`. There is no seeder for them. You load them through the application, signed in as the operator.

The trigger addresses belong to one account. Each account gets four, on `SEED_TRIGGER_DOMAIN`. Those rows live in `seed_addresses`. The application writes them. You do not type them in.

A seed test starts when Inbound Parse receives mail at one active trigger address. IMAP then looks for that same message in every active panel inbox.

## Create the operator

The Inboxes page is `/admin/seed-inboxes`. Only a user with `is_admin` can open it. Everyone else gets a 403.

The first account created through `/register` is that operator. For local development, create the operator and a regular account with:

```bash
laravel dev:users
```

That creates `admin@example.com` as the admin and `user@example.com` as a regular user, both with the password `password`, and writes four trigger addresses for each team. It still does not create panel inboxes. `laravel db:seed` does the same for those two accounts, and also loads the blocklist catalog. Running either command again does not change an account that already exists.

`APP_KEY` has to be set before you add an inbox. The mailbox password is encrypted with that key. A later key change cannot read passwords saved under the old one.

Set `SEED_TRIGGER_DOMAIN` to a domain Inbound Parse already receives before anyone opens the seed list. Trigger addresses are built as a random local part plus `@` plus that domain.

## Add a panel inbox

Sign in as the operator and open Inboxes. Each inbox is one form submission.

| Field | What to enter |
| --- | --- |
| Provider | `gmail`, `outlook`, or `imap` |
| Address | The address customers should put on the test message |
| Host | Leave blank for Gmail or Outlook. Required for `imap` |
| Port | Leave blank or `0` to use 993 |
| Encryption | `tls`, `starttls`, or `none` |
| Username | The IMAP login |
| Password | The IMAP password. For Gmail this is usually an app password |

Blank host and port are filled in on the server.

| Provider | Host | Port |
| --- | --- | --- |
| gmail | imap.gmail.com | 993 |
| outlook | outlook.office365.com | 993 |
| imap | you must supply the host | 993 if you left the port empty |

The row is stored with `active` true. The folder map is chosen from the provider and saved on the inbox. Gmail searches `INBOX`, `[Gmail]/Promotions`, `[Gmail]/Social`, `[Gmail]/Updates`, and `[Gmail]/Spam`. Outlook and a generic IMAP inbox search `Inbox` or `INBOX`, plus `Junk`.

Use Test connection on the saved row. That signs in over IMAP and does not search for a message. A failure comes back as "Could not sign in to that mailbox." The password is not shown again on this page or on the customer seed list.

Removing an inbox marks it inactive and keeps the row. Customers only see inboxes that are still active. Past placement results stay on the seed test.

## Where the customer list comes from

From Seed tests, choose View seed list. The page is `/seed-list`. Download CSV saves the same addresses as `seed-list-YYYY-MM-DD.csv`.

Active rows in `seed_inboxes` are listed there as provider and address. Passwords, hosts, and usernames stay off that page.

If that account has fewer than four active trigger addresses, opening the page creates the missing ones. `laravel db:seed` already did this for the demo team. A normal registration does it for the new team. Rotating an address, which only an owner or an admin can do, marks the old row inactive and inserts a new active one. Mail to the inactive address no longer starts a test.

After both sides exist, a customer sends one message to every panel address and to one of their four trigger addresses.
