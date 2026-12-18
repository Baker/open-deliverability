# Add a SpamRATS key

The SpamRATS row ships turned off. A lookup without your key does not get an answer. SpamRATS documents the query as `{reversed}.{APIKEY}.{zone}`.

The key comes from a free registration at [spamrats.com/subscription.php](https://www.spamrats.com/subscription.php). Their usage page is [spamrats.com/lists.php](https://www.spamrats.com/lists.php).

## Paste the key into the query zone

Sign in as an admin and open Blocklists at `/admin/blocklists`. Edit the SpamRATS row. Set Query zone to your key, a dot, and `all.spamrats.com`. Save, then enable the row.

For a key `abc123` the query zone is `abc123.all.spamrats.com`. A check for `1.2.3.4` looks up `4.3.2.1.abc123.all.spamrats.com`.

This catalog uses RATS-All. One query reports Dyna, NoPtr, Spam, and Auth.

| Code | List |
| --- | --- |
| `127.0.0.36` | RATS-Dyna |
| `127.0.0.37` | RATS-NoPtr |
| `127.0.0.38` | RATS-Spam |
| `127.0.0.43` | RATS-Auth |

RATS-Auth is `{key}.auth.spamrats.com`. SpamRATS says it is for login attempts, including SMTP, IMAP, and POP, and that the only header address you should check against it is `X-Originating-IP`. This catalog does not ship that row. A hit on the All row with `127.0.0.43` is that list.

SpamRATS refuses open resolvers such as 1.1.1.1. This app sends the lookup to the DNS server configured on the machine. That server needs a PTR record, or the keyed query still gets no answer.

Delist at [spamrats.com/removal.php](https://www.spamrats.com/removal.php).
