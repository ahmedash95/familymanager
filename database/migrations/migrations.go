package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_20_000001_create_profiles_table", Run: createProfilesTable},
	{Name: "2026_12_20_000002_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_20_000003_create_tags_table", Run: createTagsTable},
	{Name: "2026_12_20_000004_create_document_entities_table", Run: createDocumentEntitiesTable},
	{Name: "2026_12_20_000005_create_document_versions_table", Run: createDocumentVersionsTable},
	{Name: "2026_12_20_000006_create_document_search_fts", Run: createDocumentSearchFTS},
	{Name: "2026_12_20_000007_create_ai_tables", Run: createAITables},
	{Name: "2026_12_20_000008_create_paperless_imports_table", Run: createPaperlessImportsTable},
	{Name: "2026_12_20_000009_create_scan_tables", Run: createScanTables},
}
