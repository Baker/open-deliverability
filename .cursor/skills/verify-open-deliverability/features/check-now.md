# Check now and listing history

Check now looks up a saved IP or domain against the enabled blocklists. A listed answer shows on the monitor page and opens a history row. A later check, at least one minute after the first, keeps that listing open while the monitor is still listed.

## Sub-features

- `check-listed` runs Check now and marks the monitor listed.
- `check-history` shows an open Spamhaus ZEN listing.
- `check-still-listed` keeps that listing open after a second Check now.

## How to get to it (user POV)

- Open a saved IP from `IP addresses`, then choose `Check now`.
- Open a saved domain from `Domains`, then choose `Check now`.
- Open a listed monitor from `Listed now` or `Recent checks` on the dashboard, then choose `Check now`.
- Open a group member, then choose `Check now`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- No monitored IP exists yet. A fresh launch is that state.
- Launch pointed DNS at the verification stub. `203.0.113.10` lists on Spamhaus ZEN and is clean on the other lists.
- `doctor` reports the expected URL, isolated database, and DNS stub.

- **Sign in.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Save the address.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-ips`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Label" --value "Edge"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Address" --value "203.0.113.10"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add IP"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "203.0.113.10"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "unknown"`.
- **Check now.** Choose `Check now`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Check now"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "On a blocklist now."`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "History"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "still listed"`.
- **Confirm the row.** Read it back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select address, last_status from monitored_ips" --expect "203.0.113.10	listed"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select status, return_code from blocklist_checks where status = 'listed'" --expect "listed	127.0.0.2"`.
- **Second check.** Wait until the next check is a new sweep, then choose `Check now` again. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser wait --ms 61000` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Check now"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "still listed"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select last_status from monitored_ips" --expect "listed"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(distinct checked_at) from blocklist_checks where status = 'listed'" --expect "2"`.
- **Proof.** Capture the monitor page. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/check-now/monitor.aria.txt` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/check-now/monitor.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "203.0.113.10"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "still listed"`.

## Gotchas

- `QUEUE_CONNECTION=sync` runs the check inside the request. Wait for `On a blocklist now.` after `Check now`. Domain Check now toast reads `Checks queued.` and also runs DNS health. IP Check now toast reads `Blocklist and reverse DNS checks queued.` The toast is not the result.
- The verification stub answers NXDOMAIN for every name except `10.113.0.203.zen.spamhaus.org`, which returns `127.0.0.2`. Do not point this recipe at public DNS.
- `listed` appears on the status badge and on the lookup row, so the page assertion is `On a blocklist now.` and `still listed`.
- `Spamhaus ZEN` appears on the lookup row and again on the history row. An unscoped exact text match hits both.
- Answers less than a minute apart are one sweep. Wait 61000 ms before the second `Check now`.
- One clean check is not a delisting. This recipe keeps the stub listing on both checks. The listing-history property test covers a later clean answer.
- Domain `Check now` uses the same monitor page. This stub lists only `203.0.113.10` on Spamhaus ZEN, so the listed proof stays on that IP.
