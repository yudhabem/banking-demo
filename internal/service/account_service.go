package service

import (
	"github.com/yudhabem/banking-demo/internal/model"
	"github.com/yudhabem/banking-demo/internal/repository"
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
