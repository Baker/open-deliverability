package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_create_deliverability_tables", Run: createDeliverabilityTables},
	{Name: "0001_01_01_000004_allow_multiple_seed_addresses", Run: allowMultipleSeedAddresses},
	{Name: "0001_01_01_000005_query_uribl_multi", Run: queryURIBLMulti},
	{Name: "0001_01_01_000006_read_surbl_multi", Run: readSURBLMulti},
	{Name: "0001_01_01_000007_expand_blocklist_catalog", Run: expandBlocklistCatalog},
	{Name: "0001_01_01_000008_add_blocklist_links", Run: addBlocklistLinks},
	{Name: "0001_01_01_000009_fill_blocklist_delist_urls", Run: fillBlocklistDelistURLs},
	{Name: "0001_01_01_000010_seed_keyed_blocklists", Run: seedKeyedBlocklists},
	{Name: "0001_01_01_000011_split_blocklist_ip_kinds", Run: splitBlocklistIPKinds},
	{Name: "0001_01_01_000012_remember_monitored_ip_kind", Run: rememberMonitoredIPKind},
	{Name: "0001_01_01_000013_disable_spamrats", Run: disableSpamRATS},
	{Name: "0001_01_01_000014_fill_remaining_blocklist_delist_urls", Run: fillRemainingBlocklistDelistURLs},
	{Name: "0001_01_01_000015_create_groups_table", Run: createGroupsTable},
	{Name: "0001_01_01_000016_add_description_to_groups_table", Run: addGroupDescription},
	{Name: "0001_01_01_000017_lowercase_names", Run: LowercaseNames},
	{Name: "0001_01_01_000018_encrypt_blocklist_query_zones", Run: EncryptBlocklistQueryZones},
	{Name: "0001_01_01_000019_drop_separate_spamrats_lists", Run: DropSeparateSpamRATSLists},
	{Name: "0001_01_01_000020_keep_one_operator", Run: KeepOneOperator},
	{Name: "0001_01_01_000021_create_monitor_imports", Run: createMonitorImports},
	{Name: "0001_01_01_000022_add_group_id_to_monitor_import_rows", Run: addGroupIDToMonitorImportRows},
	{Name: "0001_01_01_000023_add_dismissed_import_ids_to_users_table", Run: addDismissedImportIDsToUsersTable},
	{Name: "0001_01_01_000024_harden_monitor_and_delist_urls", Run: HardenMonitorAndDelistURLs},
	{Name: "0001_01_01_000025_create_listing_events_table", Run: createListingEventsTable},
	{Name: "0001_01_01_000026_add_listing_event_source", Run: addListingEventSource},
	{Name: "0001_01_01_000027_listing_alert_emails", Run: listingAlertEmails},
}
