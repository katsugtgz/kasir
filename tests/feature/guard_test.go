package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/model"

	"kasir/database/factories"
	"kasir/internal/guard"
	"kasir/models"
	"kasir/tests"
)

func TestOversizedAndOutOfRangeInputIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	cashier := client.ActingAs(&user)

	cashier.Post("/catalog/items", url.Values{
		"name":  {strings.Repeat("A", guard.MaxItemName+1)},
		"price": {"1000"},
		"stock": {"5"},
	})

	cashier.Post("/catalog/items", url.Values{
		"name":  {"Kopi"},
		"price": {strconv.Itoa(guard.MaxPrice + 1)},
		"stock": {"5"},
	})

	cashier.Post("/catalog/items", url.Values{
		"name":  {"Kopi"},
		"price": {"1000"},
		"stock": {strconv.Itoa(guard.MaxStock + 1)},
	})

	cashier.Post("/catalog/items", url.Values{
		"name":  {"Kopi"},
		"price": {"-500"},
		"stock": {"5"},
	})

	items, err := model.Query[models.Item]().Get(cashier.Context())
	if err != nil {
		t.Fatalf("load items: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("items = %d, want 0 after rejected input", len(items))
	}

	cashier.Post("/catalog/items", url.Values{
		"name":  {"Kopi"},
		"price": {"5000"},
		"stock": {"10"},
	})

	items, err = model.Query[models.Item]().Get(cashier.Context())
	if err != nil {
		t.Fatalf("reload items: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}

	cashier.Post("/cart", url.Values{
		"item_id": {strconv.FormatInt(items[0].ID, 10)},
		"qty":     {strconv.Itoa(guard.MaxQty + 1)},
	})

	carts, err := model.Query[models.Cart]().Get(cashier.Context())
	if err != nil {
		t.Fatalf("load carts: %v", err)
	}
	if len(carts) != 0 {
		t.Fatalf("carts = %d, want 0 after an over-limit quantity", len(carts))
	}
}

func TestCatalogStopsAtTheItemCap(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	cashier := client.ActingAs(&user)

	for i := 0; i < guard.MaxItems; i++ {
		item := models.Item{Name: "Barang " + strconv.Itoa(i), Price: 1000, Stock: 10}
		if err := model.Create(cashier.Context(), &item); err != nil {
			t.Fatalf("seed item %d: %v", i, err)
		}
	}

	response := cashier.Post("/catalog/items", url.Values{
		"name":  {"Barang Ekstra"},
		"price": {"1000"},
		"stock": {"1"},
	})
	if !strings.Contains(response.Body, "Katalog penuh") {
		t.Fatal("creating past the item cap must tell the user the catalog is full")
	}

	count, err := model.Query[models.Item]().Count(cashier.Context())
	if err != nil {
		t.Fatalf("count items: %v", err)
	}
	if int(count) != guard.MaxItems {
		t.Fatalf("items = %d, want the cap %d", count, guard.MaxItems)
	}
}

func TestCartPostingIsRateLimited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	cashier := client.ActingAs(&user)

	item := models.Item{Name: "Teh", Price: 3000, Stock: 100}
	if err := model.Create(cashier.Context(), &item); err != nil {
		t.Fatalf("seed item: %v", err)
	}

	form := url.Values{"item_id": {strconv.FormatInt(item.ID, 10)}, "qty": {"1"}}

	throttled := false
	for i := 0; i < 200; i++ {
		if cashier.Post("/cart", form).Status == 429 {
			throttled = true

			break
		}
	}

	if !throttled {
		t.Fatal("posting past the throttle limit must return 429")
	}
}
