package models

import "time"

type Transaction struct {
	ID           int64     `json:"id"`
	Code         string    `json:"code"`
	UserID       int64     `json:"user_id"`
	Total        int64     `json:"total"`
	Paid         int64     `json:"paid"`
	ChangeAmount int64     `json:"change_amount"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
