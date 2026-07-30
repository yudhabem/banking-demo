package service

import (
	"fmt"
	"strconv"
	"time"

	"github.com/yudhabem/banking-demo/internal/auth"
	"github.com/yudhabem/banking-demo/internal/dto"
	"github.com/yudhabem/banking-demo/internal/model"
	"github.com/yudhabem/banking-demo/internal/repository"
)

type AuthService struct {
	userRepo    *repository.UserRepository
	accountRepo *repository.AccountRepository
}

func NewAuthService(
	userRepo *repository.UserRepository,
	accountRepo *repository.AccountRepository,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		accountRepo: accountRepo,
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

	err = auth.CheckPassword(user.Password, req.Password)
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

func (s *AuthService) Register(req dto.RegisterRequest) (*dto.RegisterResponse, error) {

	exists, err := s.userRepo.ExistsByUsername(req.Username)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, fmt.Errorf("username already exists")
	}

	exists, err = s.userRepo.ExistsByEmail(req.Email)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, fmt.Errorf("email already exists")
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Name:     req.Name,
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
		Role:     "USER",
		Status:   "ACTIVE",
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	account := &model.Account{
		UserID:        user.ID,
		AccountNumber: generateAccountNumber(),
		AccountName:   user.Name,
		AccountType:   "SAVING",
		Currency:      "IDR",
		Balance:       0,
		Status:        "ACTIVE",
	}

	if err := s.accountRepo.Create(account); err != nil {
		return nil, err
	}

	return &dto.RegisterResponse{
		Username:      user.Username,
		AccountNumber: account.AccountNumber,
	}, nil
}

func generateAccountNumber() string {
	return strconv.FormatInt(time.Now().UnixMilli(), 10)
}
