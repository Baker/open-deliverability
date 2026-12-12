# Add a SpamRATS key

The SpamRATS rows ship turned off. A lookup without your key does not get an answer. SpamRATS documents the query as `{reversed}.{APIKEY}.{zone}`.

The key comes from a free registration at [spamrats.com/subscription.php](https://www.spamrats.com/subscription.php). The same key is used on every SpamRATS row. What changes is the zone after it. Their usage page is [spamrats.com/lists.php](https://www.spamrats.com/lists.php).

## Paste the key into the query zone

Sign in as an admin and open Block lists at `/admin/blocklists`. Edit the row. Set Query zone to your key, a dot, and that row's public zone. Save, then enable the row.

For a key `abc123` the spam list's query zone is `abc123.spam.spamrats.com`. A check for `1.2.3.4` looks up `4.3.2.1.abc123.spam.spamrats.com`.

SpamRATS says most mail servers should query Dyna, NoPtr, and Spam separately. All is the one-query version of those lists, and it also reports Auth. Enable the rows you actually want. Leave the others off.

| List | What it checks | Query zone |
| --- | --- | --- |
| SpamRATS | Dyna, NoPtr, Spam, and Auth in one answer | `{key}.all.spamrats.com` |
| SpamRATS Spam | Hosts they have seen sending spam | `{key}.spam.spamrats.com` |
| SpamRATS Dyna | Dynamic and residential addresses | `{key}.dyna.spamrats.com` |
| SpamRATS NoPtr | Addresses with no reverse DNS | `{key}.noptr.spamrats.com` |

A listing on the All row uses one of these return codes.

| Code | List |
| --- | --- |
| `127.0.0.36` | RATS-Dyna |
| `127.0.0.37` | RATS-NoPtr |
| `127.0.0.38` | RATS-Spam |
| `127.0.0.43` | RATS-Auth |

## Zones that are not rows

RATS-Auth is `{key}.auth.spamrats.com`. SpamRATS says it is for login attempts, including SMTP, IMAP, and POP, and that the only header address you should check against it is `X-Originating-IP`. This catalog does not ship that row. A hit on the All row with `127.0.0.43` is that list.

SpamRATS refuses open resolvers such as 1.1.1.1. This app sends the lookup to the DNS server configured on the machine. That server needs a PTR record, or the keyed query still gets no answer.

Delist at [spamrats.com/removal.php](https://www.spamrats.com/removal.php).
