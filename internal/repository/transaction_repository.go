package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/yudhabem/banking-demo/internal/dto"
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
			transaction_type,
			from_account_id,
			to_account_id,
			amount,
			description,
			status
		)
		VALUES
		(
			$1,$2,$3,$4,$5,$6,$7
		)
		`,
		trx.ReferenceNo,
		trx.TransactionType,
		trx.FromAccountID,
		trx.ToAccountID,
		trx.Amount,
		trx.Description,
		trx.Status,
	)

	return err
}

func (r *TransactionRepository) FindHistoryByUserID(
	tx pgx.Tx,
	userID string,
) ([]dto.HistoryResponse, error) {

	rows, err := tx.Query(
		context.Background(),
		`
		SELECT
			t.reference_no,
			t.transaction_type,
			t.amount,
			t.description,
			t.status,
			t.created_at
		FROM transactions t
		LEFT JOIN accounts fa
			ON t.from_account_id = fa.id
		LEFT JOIN accounts ta
			ON t.to_account_id = ta.id
		WHERE
			fa.user_id = $1
			OR ta.user_id = $1
		ORDER BY t.created_at DESC
		`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var histories []dto.HistoryResponse

	for rows.Next() {

		var history dto.HistoryResponse

		if err := rows.Scan(
			&history.ReferenceNo,
			&history.TransactionType,
			&history.Amount,
			&history.Description,
			&history.Status,
			&history.CreatedAt,
		); err != nil {
			return nil, err
		}

		histories = append(histories, history)
	}

	return histories, nil
}
