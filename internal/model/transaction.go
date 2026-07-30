package model

import "time"

type Transaction struct {
	ID              string    `json:"id"`
	ReferenceNo     string    `json:"reference_no"`
	TransactionType string    `json:"transaction_type"`

	FromAccountID *string `json:"from_account_id"`
	ToAccountID   *string `json:"to_account_id"`

	Amount      float64   `json:"amount"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
