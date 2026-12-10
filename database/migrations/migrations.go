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
}
