package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yudhabem/banking-demo/internal/model"
)

type AccountRepository struct {
	db *pgxpool.Pool
}

func NewAccountRepository(db *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{
		db: db,
	}
}

// Create inserts a new account.
func (r *AccountRepository) Create(account *model.Account) error {

	_, err := r.db.Exec(
		context.Background(),
		`
		INSERT INTO accounts (
			user_id,
			account_number,
			account_name,
			account_type,
			currency,
			balance,
			status
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7
		)
		`,
		account.UserID,
		account.AccountNumber,
		account.AccountName,
		account.AccountType,
		account.Currency,
		account.Balance,
		account.Status,
	)

	return err
}

func (r *AccountRepository) FindAll() ([]model.Account, error) {

	rows, err := r.db.Query(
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
		ORDER BY account_number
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

	return accounts, nil
}

func (r *AccountRepository) FindByUserID(userID string) (*model.Account, error) {

	var account model.Account

	err := r.db.QueryRow(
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
		WHERE user_id = $1
		LIMIT 1
		`,
		userID,
	).Scan(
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

	return &account, nil
}

func (r *AccountRepository) FindByAccountNumber(accountNumber string) (*model.Account, error) {

	var account model.Account

	err := r.db.QueryRow(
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
		WHERE account_number = $1
		`,
		accountNumber,
	).Scan(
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

	return &account, nil
}

func (r *AccountRepository) FindByAccountNumberForUpdate(
	tx pgx.Tx,
	accountNumber string,
) (*model.Account, error) {

	var account model.Account

	err := tx.QueryRow(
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
		WHERE account_number = $1
		FOR UPDATE
		`,
		accountNumber,
	).Scan(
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

	return &account, nil
}

func (r *AccountRepository) Debit(
	tx pgx.Tx,
	accountID string,
	amount float64,
) error {

	_, err := tx.Exec(
		context.Background(),
		`
		UPDATE accounts
		SET
			balance = balance - $1,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
		`,
		amount,
		accountID,
	)

	return err
}

func (r *AccountRepository) Credit(
	tx pgx.Tx,
	accountID string,
	amount float64,
) error {

	_, err := tx.Exec(
		context.Background(),
		`
		UPDATE accounts
		SET
			balance = balance + $1,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
		`,
		amount,
		accountID,
	)

	return err
}
