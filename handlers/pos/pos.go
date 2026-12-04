package pos

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"kasir/actions"
	"kasir/internal/guard"
	"kasir/internal/pos"
	"kasir/models"
)

type ItemRow struct {
	Item     models.Item
	Category string
}

type CartLine struct {
	Item     models.Item
	Category string
	Cart     models.Cart
	Subtotal int64
}

type RegisterPage struct {
	Title string
	Items []ItemRow
	Lines []CartLine
	Total int64
}

type CartInput struct {
	ItemID int64 `json:"item_id"`
	Qty    int64 `json:"qty"`
}

func (f *CartInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ItemID, rule.Required),
		rule.Field(&f.Qty, rule.Required, rule.Min(1), rule.Max(guard.MaxQty)),
	)
}

type CheckoutInput struct {
	Paid int64 `json:"paid"`
}

func (f *CheckoutInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Paid, rule.Required, rule.Min(1), rule.Max(guard.MaxPaid)))
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	items, err := model.Query[models.Item]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	carts, err := model.Query[models.Cart]().WhereEq("user_id", user.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	names, err := categoryNames(r)
	if err != nil {
		return web.Fail(err)
	}

	byID := make(map[int64]models.Item, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}

	rows := make([]ItemRow, 0, len(items))
	for _, item := range items {
		rows = append(rows, ItemRow{Item: item, Category: categoryName(names, item)})
	}

	lines := make([]CartLine, 0, len(carts))
	total := int64(0)
	for _, cart := range carts {
		item, ok := byID[cart.ItemID]
		if !ok {
			continue
		}

		subtotal := pos.Subtotal(item.Price, cart.Qty)
		total += subtotal
		lines = append(lines, CartLine{Item: item, Category: categoryName(names, item), Cart: cart, Subtotal: subtotal})
	}

	return web.View("pos.register", RegisterPage{Title: "Kasir", Items: rows, Lines: lines, Total: total})
}

func AddToCart(r *web.Request) *web.Response {
	form, err := r.Validate[CartInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	item, err := model.Find[models.Item](r, form.ItemID)
	if err != nil {
		return web.Fail(err)
	}

	qty := form.Qty
	if qty < 1 {
		qty = 1
	}

	if item.Stock < qty {
		return flashBack(r, "Stok "+item.Name+" tinggal "+formatInt(item.Stock)+".")
	}

	line, err := model.Query[models.Cart]().WhereEq("user_id", user.ID).WhereEq("item_id", item.ID).Sole(r)
	if err != nil && !isMissing(err) {
		return web.Fail(err)
	}

	if isMissing(err) {
		lines, err := model.Query[models.Cart]().WhereEq("user_id", user.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}

		if !guard.Fits(int(lines), guard.MaxCartLines) {
			return flashBack(r, "Keranjang penuh: maksimal "+formatInt(int64(guard.MaxCartLines))+" jenis barang.")
		}

		cart := models.Cart{UserID: user.ID, ItemID: item.ID, Qty: qty}
		if err := model.Create(r, &cart); err != nil {
			return web.Fail(err)
		}

		return web.Redirect("/")
	}

	if item.Stock < line.Qty+qty {
		return flashBack(r, "Stok "+item.Name+" tinggal "+formatInt(item.Stock)+".")
	}

	if err := model.Update(r, &line, db.Values{"qty": line.Qty + qty}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func UpdateCart(r *web.Request) *web.Response {
	form, err := r.Validate[CartInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	line, err := model.Query[models.Cart]().WhereEq("user_id", user.ID).WhereEq("item_id", form.ItemID).Sole(r)
	if isMissing(err) {
		return web.Redirect("/")
	}
	if err != nil {
		return web.Fail(err)
	}

	if form.Qty < 1 {
		if err := model.Delete(r, &line); err != nil {
			return web.Fail(err)
		}

		return web.Redirect("/")
	}

	item, err := model.Find[models.Item](r, form.ItemID)
	if err != nil {
		return web.Fail(err)
	}

	if item.Stock < form.Qty {
		return flashBack(r, "Stok "+item.Name+" tinggal "+formatInt(item.Stock)+".")
	}

	if err := model.Update(r, &line, db.Values{"qty": form.Qty}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func RemoveFromCart(r *web.Request) *web.Response {
	form, err := r.Validate[CartInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	line, err := model.Query[models.Cart]().WhereEq("user_id", user.ID).WhereEq("item_id", form.ItemID).Sole(r)
	if isMissing(err) {
		return web.Redirect("/")
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &line); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func ClearCart(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if _, err := db.Exec(r, "delete from carts where user_id = ?", user.ID); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}

func Checkout(r *web.Request) *web.Response {
	form, err := r.Validate[CheckoutInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	transaction, err := actions.Checkout(r, user.ID, form.Paid)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrEmptyCart), errors.Is(err, actions.ErrUnderpaid), errors.Is(err, actions.ErrInsufficientStock):
			return flashBack(r, err.Error())
		}

		return web.Fail(err)
	}

	return web.RedirectRoute("transactions.show", "transaction", transaction.ID)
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

func categoryName(names map[int64]string, item models.Item) string {
	if item.CategoryID == nil {
		return "Tanpa Kategori"
	}

	if name, ok := names[*item.CategoryID]; ok {
		return name
	}

	return "Tanpa Kategori"
}

func flashBack(r *web.Request, message string) *web.Response {
	r.Session().Flash("error", message)

	return web.Redirect("/")
}

func isMissing(err error) bool {
	var missing *db.NotFoundError

	return errors.As(err, &missing)
}
