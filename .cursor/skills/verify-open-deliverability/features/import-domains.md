# Import domains

Import domains lets a signed-in person upload a CSV of domains or URLs, review the normalized hosts that will be added, set a label or group on a selected row, and see skipped rows before the import runs. A URL is stored as its host.

## Sub-features

- `domain-import-review` shows the host in the ready table and lists the invalid domain and the duplicate in the skipped table.
- `domain-import-edit` saves a label and a new group on the selected ready row.
- `domain-import-save` stores the host once, with that label and group, and leaves the invalid domain off the list.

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
- **Review.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Review domains"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role checkbox --name "Select news.example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser missing --text "https://News.Example.com/inbox"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "1 addresses or domains will be imported."`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Will not be imported"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Invalid domain"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "example.invalidtld"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Duplicate in file"`.
- **Edit the row.** Select the host, open the cog, and save a label and a new group. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role checkbox --name "Select news.example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Edit news.example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role heading --name "Edit news.example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "Label" --value "Desk" --within-role dialog --within-name "Edit news.example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser select --label "Group" --option "Add a group" --within-role dialog --within-name "Edit news.example.com"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser fill --label "New group" --value "News" --within-role dialog --within-name "Edit news.example.com"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Save" --within-role dialog --within-name "Edit news.example.com"`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Desk"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "News"`.
- **Import.** Choose `Import` on the review page. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser click --role button --name "Import"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Finished"`.
- **Confirm the list.** Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser goto /monitored-domains`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "news.example.com"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser missing --role link --name "example.invalidtld"`.
- **Confirm the row.** Read it back. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select domain, label, last_status from monitored_domains" --expect "news.example.com	desk	unknown"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select name from groups" --expect "news"`, `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from group_monitored_domain" --expect "1"`, and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability db --sql "select count(*) from monitored_domains" --expect "1"`.
- **Proof.** Capture the finished list. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser snapshot --aria --path storage/framework/verify-artifacts/import-domains/list.aria.txt` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser screenshot --path storage/framework/verify-artifacts/import-domains/list.png`. Run `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --text "Open Deliverability"` and `.cursor/skills/verify-open-deliverability/bin/control-open-deliverability browser see --role link --name "news.example.com"`.

## Gotchas

- `https://News.Example.com/inbox` and the later `news.example.com` row are the same host. The review shows `news.example.com`. The second row is a duplicate and is not imported again.
- The cog appears only after the row checkbox is selected. `Add a group` reveals the new-group field.
- The queue runs inside the import request here, so the review page shows `Finished` without a worker.
- A bare name with no public suffix stays off the list. The single-add form still uses its own domain check.
- This recipe opens `Import` from the list dialog. `/monitored-domains/import` is another way in.
