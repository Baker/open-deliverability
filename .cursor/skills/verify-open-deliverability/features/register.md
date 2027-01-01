# Register

Register lets a guest create an account with a company name, confirm that email from the link in the log mail, land on the dashboard, and receive four seed trigger addresses. Extra spaces in the company name are collapsed, and that name becomes the new team's name. A signup after the launch accounts already exist is not the operator.

## Sub-features

- `register-open` opens the form from the home page.
- `register-save` creates the account, names the team from the company name, and opens Confirm your email.
- `register-gate` keeps the dashboard closed until the address is confirmed.
- `register-confirm` confirms the address from the logged link and opens the dashboard.
- `register-seeds` gives the new team four trigger addresses and makes the new account the owner.
- `register-not-operator` keeps that later account off the admin blocklist page.

## How to get to it (user POV)

- Choose `Create account` on the public header.
- Choose `Create account` on the home page.
- Open `/register`.
- After signup, open the confirmation link from the log mail.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- The browser has no session. A fresh launch is that state.
- `doctor` reports the expected URL and isolated database.

- **Header entry.** Open the home page and choose the header `Create account` link. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Create account" --within-role banner`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Create an account"`.
- **Home entry.** Open the home page and choose `Create account`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Create account" --within-role main`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Create an account"`.
- **Direct entry.** Open the form by URL. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /register`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Create an account"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role textbox --name "First name"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role textbox --name "Last name"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role textbox --name "Company name"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role textbox --name "Email"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --label "Password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role button --name "Create account"`.
- **Save.** Enter a new account and submit. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "First name" --value "Vera"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Last name" --value "Ng"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Company name" --value "  Northwind   Traders  "`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "vera@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Confirm password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Create account"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Confirm your email"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "We sent a confirmation link to vera@example.com. Open it to confirm this address."`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role button --name "Vera - Ng"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Northwind Traders"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select name from teams where id = (select current_team_id from users where email = 'vera@example.com')" --expect "Northwind Traders"`.
- **Dashboard gate.** Open `/dashboard` before confirming. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /dashboard`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Confirm your email"`.
- **Confirm the email.** Open the latest confirmation link from the server log. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser open-verification-link`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Your email is confirmed."`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Northwind Traders"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select email, email_verified_at is not null from users where email = 'vera@example.com'" --expect "vera@example.com	1"`.
- **Seed addresses.** Open the seed list. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /seed-list`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Seed list"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from seed_addresses where active = 1 and address like '%@seed.example.com' and team_id = (select current_team_id from users where email = 'vera@example.com')" --expect "4"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select role from team_memberships where user_id = (select id from users where email = 'vera@example.com')" --expect "owner"`.
- **Not the operator.** The launch accounts already exist, so this signup is not the first. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select first_name, last_name, is_admin from users where email = 'vera@example.com'" --expect "Vera	Ng	0"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /admin/blocklists --expect-status 403`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "403"`.
- **Proof.** Capture the dashboard. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /dashboard`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/register/dashboard.aria.txt`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/register/dashboard.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.

## Gotchas

- The home page has a header `Create account` link and a main `Create account` link. Click inside `--within-role main`.
- `vera@example.com` is not one of the launch accounts. A second run on the same database fails because the email is taken. Drive starts each feature from a fresh launch.
- Password and confirm password are password inputs. Fill them with `--label`.
- Company name is required. Extra spaces in `  Northwind   Traders  ` collapse to `Northwind Traders`, and that is the team name.
- The confirmation link is not on the page. `open-verification-link` reads the latest `/email/verify/` URL from this run's server log and opens it.
- Settings stays open while the new address is unverified. The dashboard, seed list, and admin pages do not.
- `Your email is confirmed.` is a toast. Assert it with `browser see --text` immediately after opening the link.
