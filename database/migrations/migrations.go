package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_create_item_categories_table", Run: createItemCategoriesTable},
	{Name: "0001_01_01_000004_create_items_table", Run: createItemsTable},
	{Name: "0001_01_01_000005_create_carts_table", Run: createCartsTable},
	{Name: "0001_01_01_000006_create_transactions_table", Run: createTransactionsTable},
	{Name: "0001_01_01_000007_create_transaction_details_table", Run: createTransactionDetailsTable},
}
