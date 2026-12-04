package models

import "time"

type Item struct {
	ID         int64     `json:"id"`
	CategoryID *int64    `json:"category_id"`
	Name       string    `json:"name"`
	SKU        string    `json:"sku"`
	Price      int64     `json:"price"`
	Stock      int64     `json:"stock"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
