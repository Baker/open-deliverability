# Log in

Log in lets a person open their own dashboard, and it leaves them on the sign-in page when the password is wrong. The form also links to Forgot password. A launch account is already verified, so a correct password opens the dashboard.

## Sub-features

- `login-header` opens the sign-in form from the public header.
- `login-home` opens the sign-in form from the public home page.
- `login-direct` opens the same form at `/login`.
- `login-forgot` shows the `Forgot password?` link on that form.
- `login-fail` stays on the sign-in page for a wrong password.
- `login-succeed` opens the dashboard for `user@example.com`.
- `login-settings` shows the account button after that sign-in. The button is `First - Last` when both names are set, otherwise the email. The sidebar also shows the `Team` folder, `Overview`, `Members`, and the current team name.

## How to get to it (user POV)

- Choose `Log in` on the public header.
- Choose `Log in` on the home page, under the introduction.
- Open `/login`.
- Choose `Forgot password?` on the sign-in form.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- The browser has no session. A fresh launch is that state. After a previous sign-in, run cleanup and launch again.
- `doctor` reports the expected URL and isolated database.

- **Header entry.** Open the home page and choose the header `Log in` link. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Log in" --within-role banner`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Log in"`.
- **Home entry.** Open the home page and choose the `Log in` link under the introduction. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Log in" --within-role main`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Log in"`.
- **Direct entry.** Open the form by URL. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Log in"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role textbox --name "Email"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --label "Password"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "Forgot password?"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role button --name "Log in"`.
- **Wrong password.** Enter the real email and a wrong password, then submit. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "wrong-password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Log in"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "These credentials do not match our records."`.
- **Sign in.** Enter the password `password` and submit. The failed attempt leaves `user@example.com` in Email. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Proof.** Capture the dashboard. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/log-in/dashboard.aria.txt` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/log-in/dashboard.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "IP addresses" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "Domains" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "Groups" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "Import history" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "Seed tests" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role button --name "Team" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "Overview" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "Members" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Regular"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role button --name "Regular - User" --within-role navigation`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser missing --role menuitem --name "Settings"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser missing --role link --name "Inboxes"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser missing --role link --name "Blocklists"`.

## Gotchas

- The header link, the introduction link, and the submit control are all named `Log in`. Click `--role button` to submit. On the home page, click `--role link` inside `--within-role main`. An unscoped link click matches both home links.
- Five failed attempts in a minute for the same email and client network still show the credential error. The next attempt shows `Too many login attempts. Please try again in` followed by the remaining seconds.
- `user@example.com` does not see `Blocklists` or `Inboxes`. Those links belong to `admin@example.com`.
- Launch accounts have two-factor off and a verified email, so a correct password opens the dashboard. An account with two-factor on stops at `/two-factor-challenge`. That challenge belongs to the two-factor recipe. An unverified account can sign in, then the dashboard sends that visit to `/email/verify`. That gate belongs to the register recipe.
- `Forgot password?` opens `/forgot-password`. The reset journey belongs to the password-reset recipe.
- Settings, Team, and Log out live in the account menu at the bottom of the sidebar. Open that menu with the account button. Account-menu `Team` opens `/user/teams`. The sidebar `Overview` link opens `/team`. `user@example.com` shows `Regular - User`. `admin@example.com` shows `Admin - User`. With the menu closed, `Settings` is not on the page. The current team name sits above that button. A launch account belongs to one team, so the menu has no `Switch to` item.
- Below 768px the sidebar is hidden behind `Menu`. This harness uses a 1280×800 viewport, so the sidebar links are the entry points.
- The password field is a password input. Fill and see it with `--label "Password"`.
- A wrong password stays on the form as a field error. Session status, such as an expired page, appears as a toast on the next page. This recipe does not produce that toast.
- After a failed sign-in, the Email field's accessible name includes the credential error. Leave that value in place and fill only Password.
