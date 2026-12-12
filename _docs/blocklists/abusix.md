# Add an Abusix key

The Abusix rows ship turned off. A lookup without your key is not a real check. Abusix documents the query as `{reversed}.{APIKEY}.{zone}`.

The key comes from your account at [app.abusix.com](https://app.abusix.com/). The same key is used on every Abusix row. What changes is the zone after it.

## Paste the key into the query zone

Sign in as an admin and open Block lists at `/admin/blocklists`. Edit the row. Set Query zone to your key, a dot, and that row's public zone. Save, then enable the row.

For a key `abc123` the spam list's query zone is `abc123.black.mail.abusix.zone`. A check for `1.2.3.4` looks up `4.3.2.1.abc123.black.mail.abusix.zone`. An IPv6 check uses that same query zone with the reversed nibbles of the address. A domain check looks up `example.com.abc123.dblack.mail.abusix.zone`.

Spam, exploit, and auth each have an IPv4 row and an IPv6 row. Paste the same query zone into both, then enable the row that matches the monitor. Policy is IPv4 only.

| List | Kind | Query zone |
| --- | --- | --- |
| Abusix Spam | IPv4 | `{key}.black.mail.abusix.zone` |
| Abusix Spam IPv6 | IPv6 | `{key}.black.mail.abusix.zone` |
| Abusix Exploit | IPv4 | `{key}.exploit.mail.abusix.zone` |
| Abusix Exploit IPv6 | IPv6 | `{key}.exploit.mail.abusix.zone` |
| Abusix Policy | IPv4 | `{key}.dynamic.mail.abusix.zone` |
| Abusix Auth | IPv4 | `{key}.authbl.mail.abusix.zone` |
| Abusix Auth IPv6 | IPv6 | `{key}.authbl.mail.abusix.zone` |
| Abusix Domain | Domain | `{key}.dblack.mail.abusix.zone` |

These are the production zones from [Abusix's zone reference](https://docs.abusix.com/docs/abusix-mail/production-zones) that this app can query. A monitor is one IP or one domain.

A listing shows Abusix's return code and a short label for that code.

Spam lists hosts that hit Abusix trap domains. `127.0.0.2` is trap, `127.0.0.3` is low reputation, and `127.0.0.200` is a manual listing. A listing lasts about 5.2 days after the last message they saw.

Exploit lists compromised hosts, proxies, VPNs, and Tor exits. `127.0.0.4` is exploit. Same hold time as spam.

Policy lists IPv4 addresses that should not send mail directly. `127.0.0.11` is generic reverse DNS. `127.0.0.12` is no reverse DNS. Abusix keeps these until the address meets their rules. A home or cloud IP with no mail hostname will show up here. Turn this row on only when that is the signal you want.

Auth lists hosts seen on their honeypots in the last 12 hours. It uses the same `127.0.0.4` exploit code. It is the short-lived cut of the exploit list.

Domain lists domains and addresses found in the body of trap mail, including domains reached by following short links. `127.0.1.1` is a message body, `127.0.1.2` is a new domain, and `127.0.1.3` is a short link. Abusix says this zone is for names in the message, not for the connecting IP, so the row is a domain check.

## Zones that are not rows

Combined (`combined.mail.abusix.zone`) is spam, exploit, and policy in one answer. The separate rows already show which list matched.

Shorthash and diskhash look up a SHA-1 of a URL path. This app does not hash URLs.

The welcome list and DNSWL are allow lists. A hit there is not a block.

Newly observed domains and newly observed IPs are not blocklists. Abusix says a listing there does not mean the address is bad.

Delist at [lookup.abusix.com/search?q=](https://lookup.abusix.com/search?q=) plus the IP or domain. The Delist button on a monitor fills that in. Abusix requires a free account on that page before it removes a listing.
