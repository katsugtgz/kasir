package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransactionDetailsTable(ctx context.Context) error {
	return schema.Create(ctx, "transaction_details", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("transaction_id")
		table.Integer("item_id")
		table.String("name")
		table.Integer("price")
		table.Integer("qty")
		table.Integer("subtotal")

		table.Index("transaction_id")
	})
}
