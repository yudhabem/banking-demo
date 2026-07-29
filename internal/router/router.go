package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yudhabem/banking-demo/internal/handler"
	"github.com/yudhabem/banking-demo/internal/middleware"
	"github.com/yudhabem/banking-demo/internal/repository"
	"github.com/yudhabem/banking-demo/internal/service"
)

func SetupRouter(db *pgxpool.Pool) *gin.Engine {

	r := gin.Default()

	// =========================
	// Repository
	// =========================
	userRepo := repository.NewUserRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	transactionRepo := repository.NewTransactionRepository()

	// =========================
	// Service
	// =========================
	userService := service.NewUserService(userRepo)
	accountService := service.NewAccountService(accountRepo)
	authService := service.NewAuthService(userRepo)
	transferService := service.NewTransferService(
		db,
		accountRepo,
		transactionRepo,
	)

	// =========================
	// Handler
	// =========================
	userHandler := handler.NewUserHandler(userService)
	accountHandler := handler.NewAccountHandler(accountService)
	authHandler := handler.NewAuthHandler(authService)
	transferHandler := handler.NewTransferHandler(transferService)

	// =========================
	// Public Routes
	// =========================
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "UP",
		})
	})

	r.POST("/login", authHandler.Login)

	// =========================
	// Protected Routes
	// =========================
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())

	api.GET("/users", userHandler.FindAll)
	api.GET("/accounts", accountHandler.FindAll)
	api.POST("/transfer", transferHandler.Transfer)

	return r
}
