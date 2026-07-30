package dto

import "time"

type HistoryResponse struct {
	ReferenceNo     string    `json:"reference_no"`
	TransactionType string    `json:"transaction_type"`
	Amount          float64   `json:"amount"`
	Description     string    `json:"description"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
}
