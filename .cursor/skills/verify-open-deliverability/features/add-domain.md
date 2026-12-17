# Add a domain

Add a domain lets a signed-in person put a sending domain on their list and see it on its own page. A value that is not a domain name stays off the list.

## Sub-features

- `domain-empty` shows the empty list.
- `domain-save` stores a label and domain and shows them on the list and the monitor page.
- `domain-reject` leaves an invalid name off the list.

## How to get to it (user POV)

- Choose `Domains` in the sidebar, under `Monitors`.
- Open `/monitored-domains`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- No monitored domain exists yet. A fresh launch is that state.
- `doctor` reports the expected URL and isolated database.

- **Open the list.** Choose `Domains`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-domains`. The heading reads `Domains` and the page shows `No domains yet.`
- **Enter the domain.** Type the label and domain. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Label" --value "News"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Domain" --value "news.example"`.
- **Save.** Choose `Add domain`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add domain"`. The page shows `Domain added.` and a link named `news.example`. The label reads `News`. The status reads `unknown`.
- **Open the monitor.** Choose that domain. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role link --name "news.example"`. The heading reads `news.example` and the text `Blocklist results for this sending domain.` is visible.
- **Confirm the row.** Read it back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select domain, label, last_status from monitored_domains"`. The row is `news.example`, `news`, `unknown`.
- **Reject a bad value.** Return to the list and submit `not a domain`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-domains`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Domain" --value "not a domain"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Add domain"`. The page shows `The domain must be a domain name.` and has no link named `not a domain`.
- **Proof.** Capture the saved list. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/add-domain/list.aria.txt` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/add-domain/list.png`. Both show `Open Deliverability` and `news.example`.

## Gotchas

- The stored domain and label are lowercased. Assert `news.example` on screen and `news` in the database.
- `unknown` means no blocklist check has run. Do not choose `Check now`. That button queries public DNS lists inside the request.
- The toast reads `Domain added.` The list link and the database row are the proof that it was saved.
