package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/yudhabem/banking-demo/internal/model"
)

type TransactionRepository struct{}

func NewTransactionRepository() *TransactionRepository {
	return &TransactionRepository{}
}

func (r *TransactionRepository) Create(tx pgx.Tx, trx *model.Transaction) error {

	_, err := tx.Exec(
		context.Background(),
		`
		INSERT INTO transactions
		(
			reference_no,
			from_account_id,
			to_account_id,
			amount,
			description,
			status
		)
		VALUES
		(
			$1,$2,$3,$4,$5,$6
		)
		`,
		trx.ReferenceNo,
		trx.FromAccountID,
		trx.ToAccountID,
		trx.Amount,
		trx.Description,
		trx.Status,
	)

	return err
}
