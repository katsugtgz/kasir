package actions

import (
	"context"
	"errors"
	"fmt"

	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"kasir/internal/pos"
	"kasir/models"
)

var (
	ErrEmptyCart         = errors.New("Keranjang masih kosong. Tambahkan barang dulu.")
	ErrUnderpaid         = errors.New("Uang bayar kurang dari total belanja.")
	ErrInsufficientStock = errors.New("Stok salah satu barang tidak mencukupi.")
)

func Checkout(ctx context.Context, userID int64, paid int64) (models.Transaction, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Transaction, error) {
		carts, err := model.Query[models.Cart]().WhereEq("user_id", userID).OrderBy("id").Get(ctx)
		if err != nil {
			return models.Transaction{}, err
		}

		if len(carts) == 0 {
			return models.Transaction{}, ErrEmptyCart
		}

		itemIDs := make([]int64, 0, len(carts))
		for _, cart := range carts {
			itemIDs = append(itemIDs, cart.ItemID)
		}

		items, err := model.Query[models.Item]().WhereIn("id", itemIDs).Get(ctx)
		if err != nil {
			return models.Transaction{}, err
		}

		byID := make(map[int64]models.Item, len(items))
		for _, item := range items {
			byID[item.ID] = item
		}

		lines := make([]pos.Line, 0, len(carts))
		details := make([]models.TransactionDetail, 0, len(carts))
		for _, cart := range carts {
			item, ok := byID[cart.ItemID]
			if !ok || item.Stock < cart.Qty {
				return models.Transaction{}, ErrInsufficientStock
			}

			lines = append(lines, pos.Line{Price: item.Price, Qty: cart.Qty})
			details = append(details, models.TransactionDetail{
				ItemID:   item.ID,
				Name:     item.Name,
				Price:    item.Price,
				Qty:      cart.Qty,
				Subtotal: pos.Subtotal(item.Price, cart.Qty),
			})
		}

		total := pos.Total(lines)
		change, ok := pos.Change(paid, total)
		if !ok {
			return models.Transaction{}, ErrUnderpaid
		}

		transaction := models.Transaction{
			Code:         code(date.Now(ctx)),
			UserID:       userID,
			Total:        total,
			Paid:         paid,
			ChangeAmount: change,
		}
		if err := model.Create(ctx, &transaction); err != nil {
			return models.Transaction{}, err
		}

		for i := range details {
			details[i].TransactionID = transaction.ID
			if err := model.Create(ctx, &details[i]); err != nil {
				return models.Transaction{}, err
			}

			result, err := db.Exec(ctx, "update items set stock = stock - ? where id = ? and stock >= ?", details[i].Qty, details[i].ItemID, details[i].Qty)
			if err != nil {
				return models.Transaction{}, err
			}

			affected, err := result.RowsAffected()
			if err != nil {
				return models.Transaction{}, err
			}

			if affected == 0 {
				return models.Transaction{}, ErrInsufficientStock
			}
		}

		if _, err := db.Exec(ctx, "delete from carts where user_id = ?", userID); err != nil {
			return models.Transaction{}, err
		}

		return transaction, nil
	})
}

func code(now time.Time) string {
	return fmt.Sprintf("TRX-%s-%03d", now.Format("20060102-150405"), now.UnixNano()%1000)
}
