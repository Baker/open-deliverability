# Password reset

Password reset lets a guest ask for a reset link, open that link from the log mail, save a new password, and sign in with it. A missing account gets the same request notice and no mail. An expired or invalid link returns to the request form.

## Sub-features

- `reset-open` opens the request form from the sign-in page.
- `reset-request` sends a reset link for a real account and shows the same notice for a missing account.
- `reset-link` opens the mailed link on the reset form.
- `reset-save` stores the new password and returns to sign-in.
- `reset-login` opens the dashboard with the new password.
- `reset-invalid` sends an invalid link back to the request form.

## How to get to it (user POV)

- Choose `Forgot password?` on `/login`.
- Open `/forgot-password`.
- Open the reset link from the log mail.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- The browser has no session. A fresh launch is that state.
- `user@example.com` exists with password `password`.
- `doctor` reports the expected URL and isolated database.

- **Open the form.** Choose `Forgot password?` on the sign-in page. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "Forgot password?"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Forgot password"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role textbox --name "Email"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role button --name "Email reset link"`.
- **Missing account.** Submit an address that has no account. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "missing@example.com"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Email reset link"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "If that email has an account, we've sent it a reset link."` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Forgot password"`.
- **Request a link.** Open the form again and submit `user@example.com`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /forgot-password`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Email reset link"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "If that email has an account, we've sent it a reset link."`.
- **Open the link.** Open the latest reset link from the server log. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser open-reset-link`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Reset password"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role textbox --name "Email"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --label "Password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --label "Confirm password"`.
- **Save the password.** Enter `new-password` twice and submit. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "new-password"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Confirm password" --value "new-password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Reset password"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Your password has been reset."` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Log in"`.
- **Sign in.** Sign in with `user@example.com` and `new-password`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "new-password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Proof.** Capture the dashboard. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/password-reset/dashboard.aria.txt` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/password-reset/dashboard.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Invalid link.** Log out, then open a bad reset URL. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Regular - User"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role menuitem --name "Log out"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /reset-password/not-a-token?email=user%40example.com`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Forgot password"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "That reset link has expired or is invalid. Request a new one."`.

## Gotchas

- The request notice is the same for a real account and a missing one. The missing-account step must not be treated as proof that mail was sent. The later `open-reset-link` step is the proof that the real account received a link.
- The reset link is not on the page. `open-reset-link` reads the latest `/reset-password/` URL from this run's server log and opens it. `open-verification-link` only opens `/email/verify/` URLs.
- A successful reset does not sign the person in. The next page is `Log in`.
- `If that email has an account, we've sent it a reset link.`, `Your password has been reset.`, and `That reset link has expired or is invalid. Request a new one.` are toasts. Assert them with `browser see --text` immediately after the action.
- Password and confirm password are password inputs. Fill them with `--label`.
- Launch accounts start as `user@example.com` with password `password`. This recipe changes that password. Drive launches a fresh database for the next feature.
- A signed-in visit to `/forgot-password` or a reset URL goes to the dashboard. This recipe stays signed out until the new password is saved.
