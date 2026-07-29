package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yudhabem/banking-demo/internal/model"
)

type AccountRepository struct {
	DB *pgxpool.Pool
}

func NewAccountRepository(db *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{
		DB: db,
	}
}

func (r *AccountRepository) FindAll() ([]model.Account, error) {

	rows, err := r.DB.Query(
		context.Background(),
		`
		SELECT
			id,
			user_id,
			account_number,
			account_name,
			account_type,
			currency,
			balance,
			status,
			created_at
		FROM accounts
		ORDER BY created_at DESC
		`,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var accounts []model.Account

	for rows.Next() {

		var account model.Account

		err := rows.Scan(
			&account.ID,
			&account.UserID,
			&account.AccountNumber,
			&account.AccountName,
			&account.AccountType,
			&account.Currency,
			&account.Balance,
			&account.Status,
			&account.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}
