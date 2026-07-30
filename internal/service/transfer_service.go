package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yudhabem/banking-demo/internal/dto"
	"github.com/yudhabem/banking-demo/internal/model"
	"github.com/yudhabem/banking-demo/internal/repository"
)

type TransferService struct {
	db              *pgxpool.Pool
	accountRepo     *repository.AccountRepository
	transactionRepo *repository.TransactionRepository
}

func NewTransferService(
	db *pgxpool.Pool,
	accountRepo *repository.AccountRepository,
	transactionRepo *repository.TransactionRepository,
) *TransferService {
	return &TransferService{
		db:              db,
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
	}
}

func (s *TransferService) Transfer(req dto.TransferRequest) error {

	ctx := context.Background()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Lock rekening pengirim
	fromAccount, err := s.accountRepo.FindByAccountNumberForUpdate(
		tx,
		req.FromAccount,
	)
	if err != nil {
		return fmt.Errorf("sender account not found")
	}

	// Lock rekening penerima
	toAccount, err := s.accountRepo.FindByAccountNumberForUpdate(
		tx,
		req.ToAccount,
	)
	if err != nil {
		return fmt.Errorf("receiver account not found")
	}

	// Tidak boleh transfer ke rekening yang sama
	if fromAccount.AccountNumber == toAccount.AccountNumber {
		return fmt.Errorf("cannot transfer to the same account")
	}

	// Validasi saldo
	if fromAccount.Balance < req.Amount {
		return fmt.Errorf("insufficient balance")
	}

	// Debit rekening pengirim
	if err := s.accountRepo.Debit(
		tx,
		fromAccount.ID,
		req.Amount,
	); err != nil {
		return err
	}

	// Credit rekening penerima
	if err := s.accountRepo.Credit(
		tx,
		toAccount.ID,
		req.Amount,
	); err != nil {
		return err
	}

	fromID := fromAccount.ID
	toID := toAccount.ID

	// Simpan histori transaksi
	transaction := &model.Transaction{
		ReferenceNo:     uuid.NewString(),
		TransactionType: "TRANSFER",
		FromAccountID:   &fromID,
		ToAccountID:     &toID,
		Amount:          req.Amount,
		Description:     req.Description,
		Status:          "SUCCESS",
	}

	if err := s.transactionRepo.Create(tx, transaction); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func (s *TransferService) Topup(userID string, amount float64, description string) error {

        ctx := context.Background()

        tx, err := s.db.Begin(ctx)
        if err != nil {
                return err
        }

        defer func() {
                _ = tx.Rollback(ctx)
        }()

        account, err := s.accountRepo.FindByUserID(userID)
        if err != nil {
                return fmt.Errorf("account not found")
        }

        if err := s.accountRepo.Credit(
                tx,
                account.ID,
                amount,
        ); err != nil {
                return err
        }

        toID := account.ID

        transaction := &model.Transaction{
                ReferenceNo:     uuid.NewString(),
                TransactionType: "TOPUP",
                FromAccountID:   nil,
                ToAccountID:     &toID,
                Amount:          amount,
                Description:     description,
                Status:          "SUCCESS",
        }

        if err := s.transactionRepo.Create(
                tx,
                transaction,
        ); err != nil {
                return err
        }

        if err := tx.Commit(ctx); err != nil {
                return err
        }

        return nil
}

func (s *TransferService) Withdraw(
	userID string,
	amount float64,
	description string,
) error {

	ctx := context.Background()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	account, err := s.accountRepo.FindByUserID(userID)
	if err != nil {
		return fmt.Errorf("account not found")
	}

	if account.Balance < amount {
		return fmt.Errorf("insufficient balance")
	}

	if err := s.accountRepo.Debit(
		tx,
		account.ID,
		amount,
	); err != nil {
		return err
	}

	fromID := account.ID

	transaction := &model.Transaction{
		ReferenceNo:     uuid.NewString(),
		TransactionType: "WITHDRAW",
		FromAccountID:   &fromID,
		ToAccountID:     nil,
		Amount:          amount,
		Description:     description,
		Status:          "SUCCESS",
	}

	if err := s.transactionRepo.Create(
		tx,
		transaction,
	); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func (s *TransferService) History(userID string) ([]dto.HistoryResponse, error) {

	ctx := context.Background()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	histories, err := s.transactionRepo.FindHistoryByUserID(tx, userID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return histories, nil
}
