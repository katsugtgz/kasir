package receipts

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"kasir/models"
)

type IndexPage struct {
	Title        string
	Transactions []models.Transaction
	Revenue      int64
}

type ShowPage struct {
	Title       string
	Transaction models.Transaction
	Details     []models.TransactionDetail
	Cashier     string
}

func Index(r *web.Request) *web.Response {
	transactions, err := model.Query[models.Transaction]().OrderByDesc("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	revenue := int64(0)
	for _, transaction := range transactions {
		revenue += transaction.Total
	}

	return web.View("receipts.index", IndexPage{Title: "Transaksi", Transactions: transactions, Revenue: revenue})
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

	cashier := ""
	if user, err := model.Find[models.User](r, transaction.UserID); err == nil {
		cashier = user.Name
	}

	return web.View("receipts.show", ShowPage{Title: "Struk " + transaction.Code, Transaction: transaction, Details: details, Cashier: cashier})
}
