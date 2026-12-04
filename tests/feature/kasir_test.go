package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"kasir/database/factories"
	"kasir/models"
	"kasir/tests"
)

func TestCashierFlowReducesStockAndRecordsTransaction(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	cashier := client.ActingAs(&user)

	cashier.Post("/catalog/items", url.Values{
		"name":  {"Kopi Susu"},
		"price": {"15000"},
		"stock": {"5"},
	}).AssertRedirect("/catalog")

	cashier.Get("/").AssertOK().AssertSee("Kopi Susu")

	items, err := model.Query[models.Item]().Get(cashier.Context())
	if err != nil {
		t.Fatalf("load items: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}

	itemID := items[0].ID

	cashier.Post("/cart", url.Values{"item_id": {itoa(itemID)}, "qty": {"1"}}).AssertRedirect("/")
	cashier.Post("/cart", url.Values{"item_id": {itoa(itemID)}, "qty": {"2"}}).AssertRedirect("/")

	cashier.Get("/").AssertOK().AssertSee("Rp 45.000")

	cashier.Post("/checkout", url.Values{"paid": {"50000"}}).AssertRedirect("/transactions/1")

	cashier.Get("/transactions").AssertOK().AssertSee("Rp 45.000").AssertSee("Rp 50.000").AssertSee(user.Name)

	items, err = model.Query[models.Item]().Get(cashier.Context())
	if err != nil {
		t.Fatalf("reload items: %v", err)
	}
	if items[0].Stock != 2 {
		t.Fatalf("stock = %d, want 2", items[0].Stock)
	}

	carts, err := model.Query[models.Cart]().Get(cashier.Context())
	if err != nil {
		t.Fatalf("load carts: %v", err)
	}
	if len(carts) != 0 {
		t.Fatalf("carts = %d, want 0 after checkout", len(carts))
	}

	details, err := model.Query[models.TransactionDetail]().Get(cashier.Context())
	if err != nil {
		t.Fatalf("load details: %v", err)
	}
	if len(details) != 1 || details[0].Subtotal != 45000 {
		t.Fatalf("details = %+v, want one line of 45000", details)
	}
}

func TestCheckoutRejectsUnderpaymentAndOverSelling(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	cashier := client.ActingAs(&user)

	cashier.Post("/catalog/items", url.Values{
		"name":  {"Teh Botol"},
		"price": {"5000"},
		"stock": {"2"},
	}).AssertRedirect("/catalog")

	items, err := model.Query[models.Item]().Get(cashier.Context())
	if err != nil {
		t.Fatalf("load items: %v", err)
	}
	itemID := itoa(items[0].ID)

	cashier.Post("/cart", url.Values{"item_id": {itemID}, "qty": {"2"}}).AssertRedirect("/")
	cashier.Post("/cart", url.Values{"item_id": {itemID}, "qty": {"1"}}).AssertSee("Stok Teh Botol tinggal 2.")

	cashier.Get("/").AssertOK().AssertSee("Rp 10.000")
	cashier.Get("/transactions").AssertOK().AssertDontSee("TRX-")

	cashier.Post("/checkout", url.Values{"paid": {"5000"}}).AssertSee("Uang bayar kurang")

	transactions, err := model.Query[models.Transaction]().Get(cashier.Context())
	if err != nil {
		t.Fatalf("load transactions: %v", err)
	}
	if len(transactions) != 0 {
		t.Fatalf("transactions = %d, want 0 when underpaid", len(transactions))
	}
}

func itoa(value int64) string {
	if value == 0 {
		return "0"
	}

	var digits []byte
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}

	return string(digits)
}
