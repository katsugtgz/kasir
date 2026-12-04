package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransactionsTable(ctx context.Context) error {
	return schema.Create(ctx, "transactions", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.Integer("user_id")
		table.Integer("total")
		table.Integer("paid")
		table.Integer("change_amount")
		table.Timestamps()

		table.Index("user_id")
	})
}
