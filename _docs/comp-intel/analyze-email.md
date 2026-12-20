# Analyze.email

- URL: [analyze.email](https://analyze.email/)
- Read: 19 Dec 2026, homepage. The LinkedIn note in the working file was not readable.

Analyze.email is a one-address spam test. The homepage gives you an address, you send mail, and it says it will analyze the message, the mail server, the sending IP, and more. Named checks on the page: SSL certificate, SPF, DKIM, DMARC, blacklisting, images, configuration.

## What they have over us

- A no-account send-and-score loop.
- SSL on the sending host or on linked hosts.
- Image checks.
- Server configuration as a named section.

The homepage is thin. There is no public example report in this pass.

## Where we already match

Authentication on a received copy, and blocklist checks. We require an account and a seed panel. They require a send to their address.

## Gaps that matter

Little that Mail-Tester, MailGenius, and Unspam do not already specify in more detail. Image and TLS checks are the extras worth remembering when we diagnose a seed copy.

## Do not copy

A closed one-address tester with no published report format. If we add a public diagnostic, AboutMy.email and Mail-Tester are better models.
