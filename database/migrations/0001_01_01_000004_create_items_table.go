package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "items", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("category_id").Nullable()
		table.String("name")
		table.String("sku").Nullable()
		table.Integer("price")
		table.Integer("stock")
		table.Timestamps()

		table.Index("category_id")
		table.Index("name")
	})
}
