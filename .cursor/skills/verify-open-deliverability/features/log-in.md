# Log in

Log in lets a person open their own dashboard, and it leaves them on the sign-in page when the password is wrong.

## Sub-features

- `login-home` opens the sign-in form from the public home page.
- `login-direct` opens the same form at `/login`.
- `login-fail` stays on the sign-in page for a wrong password.
- `login-succeed` opens the dashboard for `user@example.com`.

## How to get to it (user POV)

- Choose `Log in` on the public header.
- Choose `Log in` on the home page, under the introduction.
- Open `/login`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- The browser has no session. A fresh launch is that state. After a previous sign-in, run cleanup and launch again.
- `doctor` reports the expected URL and isolated database.

- **Home entry.** Open the home page and choose the `Log in` link under the introduction. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Log in" --within-role main`. The heading reads `Log in`.
- **Direct entry.** Open the form by URL. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`. The heading reads `Log in`, with textboxes named `Email` and `Password` and a button named `Log in`.
- **Wrong password.** Enter the real email and a wrong password, then submit. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Password" --value "wrong-password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. The heading stays `Log in`. Wait for `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "These credentials do not match our records."` before the next step. The heading is already visible while the form is still submitting.
- **Sign in.** Enter the password `password` and submit. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Password" --value "password"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. The heading reads `Dashboard`.
- **Proof.** Capture the dashboard. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/log-in/dashboard.aria.txt` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/log-in/dashboard.png`. Both show `Open Deliverability` and `Dashboard`. The sidebar shows `IP addresses`, `Domains`, `Groups`, and `Seed tests`, and it does not show `Inboxes`.

## Gotchas

- The header link, the introduction link, and the submit control are all named `Log in`. Click `--role button` to submit. On the home page, click `--role link` inside `--within-role main`. An unscoped link click matches both home links.
- Five failed attempts in a minute for the same email replace the credential error with `Too many login attempts. Please try again later.`
- `user@example.com` does not see `Blocklists` or `Inboxes`. Those links belong to `admin@example.com`.
- Below 768px the sidebar is hidden behind `Menu`. This harness uses a 1280×800 viewport, so the sidebar links are the entry points.
