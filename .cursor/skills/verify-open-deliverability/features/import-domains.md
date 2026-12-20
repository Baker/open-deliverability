# Import domains

Import domains lets a signed-in person upload a CSV of domains or URLs, review the names that will be added, and see invalid rows before the import runs. A URL is stored as its host.

## Sub-features

- `domain-import-review` strips the URL down to the host and shows the invalid domain.
- `domain-import-save` stores the host once and leaves the invalid domain off the list.

## How to get to it (user POV)

- Choose `Domains` in the sidebar, under `Monitors`, then choose `Import`.
- Open `/monitored-domains/import`.

## Driving it with control-open-deliverability

Preconditions:

- The verification server is healthy.
- Signed in as `user@example.com`.
- No monitored domain exists yet. A fresh launch is that state.
- `doctor` reports the expected URL and isolated database.

- **Sign in.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /login`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --role textbox --name "Email" --value "user@example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Password" --value "password"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Log in"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Dashboard"`.
- **Open the list.** Choose `Domains`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-domains`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Domains"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role button --name "Import"`.
- **Upload the CSV.** Choose `Import`, then upload the fixture. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Import"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser upload --label "CSV file" --file .cursor/skills/verify-open-deliverability/fixtures/domains.csv --within-role dialog --within-name "Import domains"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Upload" --within-role dialog --within-name "Import domains"`.
- **Review.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Review domains"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "https://News.Example.com/inbox"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Invalid domain"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "example.invalidtld"`.
- **Import.** Choose `Import` on the review page. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Import"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Finished"`.
- **Confirm the list.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-domains`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "news.example.com"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser missing --role link --name "example.invalidtld"`.
- **Confirm the row.** Read it back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select domain, last_status from monitored_domains" --expect "news.example.com	unknown"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from monitored_domains" --expect "1"`.
- **Proof.** Capture the finished list. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/import-domains/list.aria.txt` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/import-domains/list.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "news.example.com"`.

## Gotchas

- `https://News.Example.com/inbox` and the later `news.example.com` row are the same host. The second row is a duplicate and is not imported again.
- The queue runs inside the import request here, so the review page shows `Finished` without a worker.
- A bare name with no public suffix stays off the list. The single-add form still uses its own domain check.
