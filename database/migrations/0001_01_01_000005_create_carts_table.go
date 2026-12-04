package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCartsTable(ctx context.Context) error {
	return schema.Create(ctx, "carts", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("user_id")
		table.Integer("item_id")
		table.Integer("qty")
		table.Timestamps()

		table.Unique("user_id", "item_id")
	})
}
