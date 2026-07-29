package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yudhabem/banking-demo/internal/handler"
	"github.com/yudhabem/banking-demo/internal/repository"
	"github.com/yudhabem/banking-demo/internal/service"
)

func SetupRouter(db *pgxpool.Pool) *gin.Engine {

	r := gin.Default()

	// ============================================
	// Repository
	// ============================================

	userRepo := repository.NewUserRepository(db)

	accountRepo := repository.NewAccountRepository(db)

	transactionRepo := repository.NewTransactionRepository()

	// ============================================
	// Service
	// ============================================

	userService := service.NewUserService(
		userRepo,
	)

	accountService := service.NewAccountService(
		accountRepo,
	)

	transferService := service.NewTransferService(
		db,
		accountRepo,
		transactionRepo,
	)

	// ============================================
	// Handler
	// ============================================

	userHandler := handler.NewUserHandler(
		userService,
	)

	accountHandler := handler.NewAccountHandler(
		accountService,
	)

	transferHandler := handler.NewTransferHandler(
		transferService,
	)

	// ============================================
	// Routes
	// ============================================

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "UP",
		})
	})

	r.GET("/users", userHandler.GetUsers)

	r.GET("/accounts", accountHandler.GetAccounts)

	r.POST("/transfer", transferHandler.Transfer)

	return r
}
