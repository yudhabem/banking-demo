package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yudhabem/banking-demo/internal/config"
	"github.com/yudhabem/banking-demo/internal/handler"
	"github.com/yudhabem/banking-demo/internal/repository"
	"github.com/yudhabem/banking-demo/internal/service"
)

func Setup(cfg *config.Config, db *pgxpool.Pool) *gin.Engine {

	r := gin.Default()

	// Health
	healthHandler := handler.NewHealthHandler(cfg)

	// User
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// Account
	accountRepo := repository.NewAccountRepository(db)
	accountService := service.NewAccountService(accountRepo)
	accountHandler := handler.NewAccountHandler(accountService)

	// Routes
	r.GET("/health", healthHandler.Health)
	r.GET("/users", userHandler.FindAll)
	r.GET("/accounts", accountHandler.FindAll)

	return r
}
