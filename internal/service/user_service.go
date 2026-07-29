package service

import (
	"github.com/yudhabem/banking-demo/internal/model"
	"github.com/yudhabem/banking-demo/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) FindAll() ([]model.User, error) {
	return s.repo.FindAll()
}
