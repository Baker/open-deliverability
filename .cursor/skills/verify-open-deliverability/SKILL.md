---
name: verify-open-deliverability
description: Drive the Open Deliverability web app in a browser against an isolated local server and prove a user-facing change. Use when a change touches pages, routes, login, account settings, teams, monitors, groups, seed tests, or admin blocklists and the proof has to be what a signed-in user sees.
---

# Verify Open Deliverability

Open Deliverability is a web app. A person can create an account with a company name, confirm that email, reset a forgotten password, sign in, change their name, email, and password, turn on two-factor authentication, invite people onto a team, and watch sending IPs and domains, group them, and read seed-test placement. Settings, Team, the theme switch, and Log out sit in the account menu at the bottom of the sidebar. Account-menu Team opens the person's teams, leave controls, and pending invitations. A new account stays on Confirm your email until the mailed link is opened. The helper drives that UI in headless Chromium against a server this run started. Feature recipes live in [features/README.md](features/README.md). Read the index, then the feature file, before driving.

The binary is `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability`. Run it from the repo root. It installs Playwright 1.62.0 into that directory on first use. That release uses the Chromium build already cached on this machine.

Secondary surfaces this skill does not drive: `GET /api/version`, `POST /api/webhooks/inbound-parse`, and `go run .` console commands. `go test` remains the test suite. This skill is the user-facing proof.

## Launch

Launch refuses when a verification server from this helper is already alive. It also refuses to attach to a `pnpm dev` server. That server uses `storage/database.sqlite` and port 8000, and driving it would write into the user's data.

From the repo root:

```bash
.cursor/skills/verify-open-deliverability/bin/control-open-deliverability launch
```

Launch does all of the following before it prints a URL:

1. Picks a free port on `127.0.0.1` and a new directory under `/tmp/open-deliverability-verify/`.
2. Generates an `APP_KEY` with `go run . key:generate --show`. That prints a key and does not write `.env`.
3. Starts a DNS stub on `127.0.0.1` and points `DATABASE_URL` at `<run>/database.sqlite`, `APP_ENV` at `local`, `SEED_TRIGGER_DOMAIN` at `seed.example.com`, `QUEUE_CONNECTION` at `sync`, and `DNSBL_NAMESERVER` at that stub. Process environment wins over `.env`, so the shared database is not opened. The stub answers NXDOMAIN except `10.113.0.203.zen.spamhaus.org`, which returns `127.0.0.2`.
4. Runs `go run . migrate` and `go run . dev:users` against that database. The accounts are `admin@example.com` and `user@example.com`, both with password `password`. Each team gets four trigger addresses at `seed.example.com`.
5. Starts `go run .` in its own process group. The queue worker and the scheduler are not started. `QUEUE_CONNECTION=sync` runs a job inside the request that pushed it.
6. Waits until `GET /login` returns 200, the body contains `Auth/Login`, and the frontend script that page references returns 200.

Assets:

- When `public/hot` exists and answers, the server loads assets through that Vite process. Launch does not start a second Vite and does not rewrite or delete `public/hot`.
- When `public/hot` exists and does not answer, launch stops and names the file. It does not delete it.
- When `public/hot` is absent and `public/build/manifest.json` is absent, launch runs `pnpm run build`, then serves those files.

Ready output includes `OD_VERIFY_HOME` and `URL`. Doctor is the gate: `GET /login` returns 200 and the page contains `Auth/Login`. A database file existing is not readiness.

Two verification instances are not supported at once. They would share the `latest` pointer and, when a build is required, `public/build`. Stop the current one with cleanup before launching another.

## Doctor

```bash
.cursor/skills/verify-open-deliverability/bin/control-open-deliverability doctor
```

Doctor is read-only. Run it before driving whenever something looks off. It exits 0 only when every line is true:

- The recorded server pid is alive.
- That pid, or a child of it, is listening on the recorded port.
- The database path is the run's sqlite file, not `storage/database.sqlite`, and the file exists.
- `GET /login` returns 200 and contains `Auth/Login`.
- The frontend script referenced by that page returns 200.
- The DNS stub pid is alive.

It prints `ok` lines for the URL, pid, database, DNS stub, login component, asset mode (`build` or `hot`), and git revision recorded at launch. A failing doctor means do not drive.

## Drive

The browser is headless Chromium at 1280×800, so the desktop sidebar is visible and the `Menu` button is not. One browser process stays open across commands, storing cookies for the run. The first browser command starts it.

```bash
.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login
.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"
.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"
.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"
.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser text
.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/example/page.aria.txt
.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/example/page.png
```

`--role` and `--name` use the accessible name, exact match. Hidden duplicates, such as the mobile header, are ignored. A command that matches more than one visible element fails. Scope a control inside an open dialog with `--within-role dialog --within-name "<dialog heading>"`. Scope a sidebar link with `--within-role navigation`. Password inputs and other fields whose accessible name comes from a label use `--label`.

`browser text` prints the `<main>` text. Success notices and session status appear as a `role="status"` toast at the bottom of the viewport, outside `<main>`, so `browser text` does not print them. `browser see --text` still finds a visible toast. The toast hides after 6 seconds, or sooner when `Dismiss` is chosen. Assert toast text immediately after the action. Toast `Dismiss` and an import-banner `Dismiss` share a name. `browser see` waits until the named element is visible and exits non-zero otherwise. `browser see --text "..." --contains` matches a visible substring. `browser missing` fails when that element is still visible. `browser download` clicks a link or button and saves the file the browser receives. `browser upload --label "CSV file" --file <path>` sets a file input. `browser select --label "Group" --option "Add a group"` chooses a visible option in a `<select>`. `browser wait --ms 61000` pauses for that many milliseconds. `browser remember-setup-key` reads the authenticator setup key from the current page. `browser fill --label "Authentication code" --totp` fills the current six-digit code for that remembered key. `browser see-recovery-codes` fails unless the security page shows eight distinct recovery codes. `browser see-seed-triggers` fails unless the page shows four distinct `@seed.example.com` addresses, and remembers them. `browser see-seed-triggers-replaced` fails unless the page now shows four different trigger addresses. `browser check-seed-csv --path <file>` fails unless that download lists the same four trigger addresses. `browser open-verification-link` opens the latest email confirmation link written to this run's server log. `browser open-reset-link` opens the latest `/reset-password/` link from that same log. `browser open-invitation-link` opens the latest `/team-invitations/` link from that same log. The isolated server uses the app's log mailer, so those links are the messages a person would open. `browser goto` fails on a status outside 200-399 unless `--expect-status` names the status the recipe expects. Paths are relative to the repo root. Proof files must stay under `storage/framework/verify-artifacts/`.

Read a row back from the isolated database with a single `SELECT`. `--expect` fails the command when no printed line equals that text:

```bash
.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select address, label, last_status from monitored_ips" --expect "203.0.113.10	edge	unknown"
```

Replay every mapped recipe:

```bash
.cursor/skills/verify-open-deliverability/bin/control-open-deliverability drive
```

Follow the feature file's commands literally. A path the recipe cannot reach is a failed proof: report the command and the unmet precondition. Do not substitute a different entry point and call the skipped one verified.

## Evidence

Write artifacts under `storage/framework/verify-artifacts/<feature-id>/`. That directory is gitignored. Cleanup does not delete it.

A proof shows the user action and the state it produced:

- The UI proof is an ARIA snapshot and a full-page screenshot. The screenshot includes the `Open Deliverability` name in the header or sidebar.
- Record the feature id, the entry point, and the URL in the note that accompanies the artifacts.
- A mutation proof also includes a second user-facing view of the saved value, plus a `SELECT` from the isolated database. A toast by itself is not proof.
- Do not prove a page by calling a model, a factory, or a test-only route. Sign in through `/login` and use the controls the feature file names.
- `QUEUE_CONNECTION=sync` is not a dry run. `Check now` performs DNS lookups inside the request against the verification stub. Do not treat a skipped queue worker as evidence that a check was skipped.
- The webhook and IMAP are external systems. This harness has no Inbound Parse and no mailbox. Do not mock them. A seed test that needs either system cannot be proved here; say so.

## Cleanup

```bash
.cursor/skills/verify-open-deliverability/bin/control-open-deliverability cleanup
```

Cleanup sends `SIGTERM` to the server process group recorded at launch, the DNS stub, and the browser process this run started. If one of those processes is still alive after a short wait, cleanup sends `SIGKILL`. It does not kill by process name. It then deletes only that run's directory under `/tmp/open-deliverability-verify/`. It does not delete `storage/framework/verify-artifacts/`, `public/hot`, `public/build`, or `storage/database.sqlite`.

Run cleanup after a failed launch attempt too, so a half-started server is not left on the port. Launch already does this when readiness fails after the process has started.

## Helpers

`.cursor/skills/verify-open-deliverability/bin/control-open-deliverability` is the only helper. It is the bash wrapper above the Node program beside it. Invoke it as shown in Launch, Doctor, Drive, and Cleanup. Playwright 1.62.0 is installed next to it, in `bin/node_modules`, which is gitignored.
