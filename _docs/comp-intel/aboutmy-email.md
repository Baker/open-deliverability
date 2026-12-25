# AboutMy.email

- URL: [aboutmy.email](https://aboutmy.email/)
- Sample: [aboutmy.email/5ce1b61](https://aboutmy.email/5ce1b61)
- Read: 19 Dec 2026, through Word to the Wise and Spam Resource writeups. The homepage fetch timed out.

AboutMy.email is a free header and MIME report from Word to the Wise. You send mail to a generated address. There is no placement test. The report is the diagnosis.

## What they have over us

From Steve Atkins' January 2024 writeup:

- SPF, DKIM, DMARC, and BIMI, including certificate and image details
- Sending IP and whether it has valid DNS
- Message size as sent, including Gmail clipping
- SMTP session
- Raw payload
- Line length, non-ASCII, non-CRLF endings
- Headers, pretty and raw, RFC 2047 decoded
- MIME structure after decoding
- Links by host
- Images by host, with file size, geometry, alt text
- Whether image and link domains align with the From domain
- TLS and IPv6 for delivery and for remote images
- HTML preview at different viewports, including images off
- List-Unsubscribe, List-Unsubscribe-Post, List-Id, and body unsubscribe links
- The DNS queries used for authentication
- A one-page Gmail and Yahoo technical-requirements summary

## Where we already match

We store headers and authentication results. We show a text preview. We do not parse MIME, links, images, unsubscribe, BIMI, or size against the clipping limit.

## Gaps that matter

This is the best public spec for seed-test diagnosis that does not depend on a rented seed farm. Size, links by host, unsubscribe, BIMI, alignment of link domains with From, and a Gmail/Yahoo checklist. HTML preview is optional.

## Do not copy

The keep-the-page-open wait loop. We already have accounts and stored tests. Steal the report sections.
