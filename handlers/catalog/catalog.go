package catalog

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"kasir/internal/guard"
	"kasir/models"
)

type ItemRow struct {
	Item     models.Item
	Category string
}

type IndexPage struct {
	Title      string
	Rows       []ItemRow
	Categories []models.ItemCategory
}

type ItemInput struct {
	Name       string `json:"name"`
	SKU        string `json:"sku"`
	CategoryID *int64 `json:"category_id"`
	Price      int64  `json:"price"`
	Stock      int64  `json:"stock"`
}

func (f *ItemInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(guard.MaxItemName)),
		rule.Field(&f.SKU, rule.Max(guard.MaxSKU)),
		rule.Field(&f.Price, rule.Required, rule.Min(0), rule.Max(guard.MaxPrice)),
		rule.Field(&f.Stock, rule.Required, rule.Min(0), rule.Max(guard.MaxStock)),
	)
}

type CategoryInput struct {
	Name string `json:"name"`
}

func (f *CategoryInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(guard.MaxCategoryName)))
}

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.Item]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.ItemCategory]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	names := make(map[int64]string, len(categories))
	for _, category := range categories {
		names[category.ID] = category.Name
	}

	rows := make([]ItemRow, 0, len(items))
	for _, item := range items {
		label := "Tanpa kategori"
		if item.CategoryID != nil {
			if name, ok := names[*item.CategoryID]; ok {
				label = name
			}
		}

		rows = append(rows, ItemRow{Item: item, Category: label})
	}

	return web.View("catalog.index", IndexPage{Title: "Katalog", Rows: rows, Categories: categories})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ItemInput]()
	if err != nil {
		return web.Fail(err)
	}

	total, err := model.Query[models.Item]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	if !guard.Fits(int(total), guard.MaxItems) {
		return flashBack(r, "Katalog penuh: maksimal "+itoa(guard.MaxItems)+" barang.")
	}

	item := models.Item{Name: form.Name, SKU: form.SKU, CategoryID: form.CategoryID, Price: form.Price, Stock: form.Stock}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("catalog.index")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ItemInput]()
	if err != nil {
		return web.Fail(err)
	}

	item, err := model.FromRoute[models.Item](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"name":        form.Name,
		"sku":         form.SKU,
		"category_id": form.CategoryID,
		"price":       form.Price,
		"stock":       form.Stock,
	}
	if err := model.Update(r, &item, values); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("catalog.index")
}

func Destroy(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.Item](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := db.Exec(r, "delete from carts where item_id = ?", item.ID); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("catalog.index")
}

func StoreCategory(r *web.Request) *web.Response {
	form, err := r.Validate[CategoryInput]()
	if err != nil {
		return web.Fail(err)
	}

	category := models.ItemCategory{Name: form.Name}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("catalog.index")
}
