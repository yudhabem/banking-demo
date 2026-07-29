package service

import (
	"fmt"

	"github.com/yudhabem/banking-demo/internal/auth"
	"github.com/yudhabem/banking-demo/internal/dto"
	"github.com/yudhabem/banking-demo/internal/repository"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(
	userRepo *repository.UserRepository,
) *AuthService {
	return &AuthService{
		userRepo: userRepo,
	}
}

func (s *AuthService) Login(req dto.LoginRequest) (string, error) {

	user, err := s.userRepo.FindByUsername(req.Username)
	if err != nil {
    		return "", err
	}

	if user.Status != "ACTIVE" {
		return "", fmt.Errorf("user is inactive")
	}

	err = auth.CheckPassword(
		user.Password,
		req.Password,
	)
	if err != nil {
		return "", fmt.Errorf("invalid username or password")
	}

	token, err := auth.GenerateToken(
		user.ID,
		user.Username,
		user.Email,
		user.Role,
	)
	if err != nil {
		return "", err
	}

	return token, nil
}
