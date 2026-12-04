package models

type TransactionDetail struct {
	ID            int64  `json:"id"`
	TransactionID int64  `json:"transaction_id"`
	ItemID        int64  `json:"item_id"`
	Name          string `json:"name"`
	Price         int64  `json:"price"`
	Qty           int64  `json:"qty"`
	Subtotal      int64  `json:"subtotal"`
}
