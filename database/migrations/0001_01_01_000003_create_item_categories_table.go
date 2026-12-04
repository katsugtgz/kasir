package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createItemCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "item_categories", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	})
}
