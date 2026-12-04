package receipts

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"kasir/models"
)

type TransactionRow struct {
	Transaction models.Transaction
	Cashier     string
}

type IndexPage struct {
	Title        string
	Transactions []TransactionRow
	Revenue      int64
}

type DetailRow struct {
	Detail   models.TransactionDetail
	Category string
}

type ShowPage struct {
	Title       string
	Transaction models.Transaction
	Details     []DetailRow
	Cashier     string
}

func Index(r *web.Request) *web.Response {
	transactions, err := model.Query[models.Transaction]().OrderByDesc("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	names := make(map[int64]string, len(users))
	for _, user := range users {
		names[user.ID] = user.Name
	}

	rows := make([]TransactionRow, 0, len(transactions))
	revenue := int64(0)
	for _, transaction := range transactions {
		revenue += transaction.Total
		rows = append(rows, TransactionRow{Transaction: transaction, Cashier: names[transaction.UserID]})
	}

	return web.View("receipts.index", IndexPage{Title: "Transaksi", Transactions: rows, Revenue: revenue})
}

func Show(r *web.Request) *web.Response {
	transaction, err := model.FromRoute[models.Transaction](r, "transaction")
	if err != nil {
		return web.Fail(err)
	}

	details, err := model.Query[models.TransactionDetail]().WhereEq("transaction_id", transaction.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := categoryNames(r)
	if err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.Item]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	itemCategories := make(map[int64]string, len(items))
	for _, item := range items {
		if item.CategoryID != nil {
			itemCategories[item.ID] = categories[*item.CategoryID]
		}
	}

	rows := make([]DetailRow, 0, len(details))
	for _, detail := range details {
		category := itemCategories[detail.ItemID]
		if category == "" {
			category = "Tanpa Kategori"
		}

		rows = append(rows, DetailRow{Detail: detail, Category: category})
	}

	cashier := ""
	if user, err := model.Find[models.User](r, transaction.UserID); err == nil {
		cashier = user.Name
	}

	return web.View("receipts.show", ShowPage{Title: "Detail Transaksi", Transaction: transaction, Details: rows, Cashier: cashier})
}

func categoryNames(r *web.Request) (map[int64]string, error) {
	categories, err := model.Query[models.ItemCategory]().Get(r)
	if err != nil {
		return nil, err
	}

	names := make(map[int64]string, len(categories))
	for _, category := range categories {
		names[category.ID] = category.Name
	}

	return names, nil
}
