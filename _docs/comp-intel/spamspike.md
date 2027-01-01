# SpamSpike

- URL: [spamspike.com](https://spamspike.com/)
- How it works: [spamspike.com/how-it-works](https://spamspike.com/how-it-works)
- Klaviyo: [spamspike.com/klaviyo](https://spamspike.com/klaviyo)
- Read: 19 Dec 2026. `how-it-works` returned 402 to a direct fetch. Product pages were read through search. Price on the homepage: $169 once, up to 10 Klaviyo accounts.

SpamSpike is not a seed tester. It reads Google Postmaster and Klaviyo, then names the campaign or flow that Google attached to a spam-rate spike.

## What they have over us

- Google Postmaster spam rate, which Klaviyo often under-reports because Gmail does not send the complaint back to the ESP.
- Feedback-ID mapping: Google prints a short id, SpamSpike resolves it to a Klaviyo campaign or flow message.
- Confidence labels: Identified, Likely, Possible.
- Recheck every six hours, Slack or email on a spike.
- Recovery tracking after a fix.
- Yahoo and Outlook read from Klaviyo delivery data, against their own baseline.
- Read-only API keys. No send, no inbox, no subscriber records.
- Query through Claude, ChatGPT, or Gemini.

Google publishes daily, about two days behind, and only above a volume bar. SpamSpike says to expect gaps under about 5,000 Gmail-bound messages a day.

## Where we already match

Nothing in this product. We do not read Postmaster. We do not talk to Klaviyo.

## Gaps that matter

Postmaster itself. Feedback-IDs next to our own seed tests and campaign headers, so a spam-rate spike can name a send. That join does not have to be Klaviyo-only.

The Klaviyo connector is a separate product. Useful if we ever integrate ESPs. Not required to store Postmaster.

## Do not copy

A Klaviyo-only license as the first Postmaster step. Read Postmaster. Map Feedback-IDs when the sending platform stamps them.
