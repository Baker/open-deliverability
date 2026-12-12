# Add an Invaluement key

Invaluement SIP, Invaluement SIP/24, and Invaluement URI ship turned off. Leave them off until each row has the hostname Invaluement assigned you.

The public names `sip.invaluement.com`, `sip24.invaluement.com`, and `uri.invaluement.com` answer `127.0.0.2` for every address. An enabled row with an empty query zone marks every monitor listed.

## Get the hostname

Request Direct Query access at [invaluement.com/freetrial](https://www.invaluement.com/freetrial/). Invaluement assigns a hostname for each list you can query. That hostname is the key. There is no public zone you can use instead.

Rsync feeds are a different product. This app only does DNS lookups, so Direct Query is the access that works here.

## Paste it into the query zone

Sign in as an admin and open Block lists at `/admin/blocklists`. Edit the row. Put the assigned hostname in Query zone and save. Then enable that row.

The public zone stays as the name of the list. The check uses the query zone instead.

| List | What it checks | Public zone |
| --- | --- | --- |
| Invaluement SIP | Sending IP | `sip.invaluement.com` |
| Invaluement SIP/24 | The IP's /24, when Invaluement has seen spam across that range | `sip24.invaluement.com` |
| Invaluement URI | Domain | `uri.invaluement.com` |

A check for `1.2.3.4` against a query zone of `abc.example.net` looks up `4.3.2.1.abc.example.net`. A domain check looks up `example.com.abc.example.net`.

Enable a row only after its own hostname is saved. The three hostnames are not interchangeable.

Delist requests go to [invaluement.com/removal](https://www.invaluement.com/removal/).
