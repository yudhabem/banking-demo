package service

import (
	"github.com/yudhabem/banking-demo/internal/model"
	"github.com/yudhabem/banking-demo/internal/repository"
	"github.com/yudhabem/banking-demo/internal/dto"
)

type AccountService struct {
	repo *repository.AccountRepository
}

func NewAccountService(repo *repository.AccountRepository) *AccountService {
	return &AccountService{
		repo: repo,
	}
}

func (s *AccountService) FindAll() ([]model.Account, error) {
	return s.repo.FindAll()
}

func (s *AccountService) GetBalance(userID string) (*dto.BalanceResponse, error) {

	account, err := s.repo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	return &dto.BalanceResponse{
		AccountNumber: account.AccountNumber,
		AccountName:   account.AccountName,
		Balance:       account.Balance,
	}, nil
}
