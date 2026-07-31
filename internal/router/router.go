package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"github.com/yudhabem/banking-demo/internal/config"
	"github.com/yudhabem/banking-demo/internal/handler"
	"github.com/yudhabem/banking-demo/internal/logger"
	"github.com/yudhabem/banking-demo/internal/middleware"
	"github.com/yudhabem/banking-demo/internal/repository"
	"github.com/yudhabem/banking-demo/internal/service"
)

func SetupRouter(cfg *config.Config, db *pgxpool.Pool) *gin.Engine {

	r := gin.New()

	// Recovery middleware
	r.Use(gin.Recovery())

	// OpenTelemetry middleware
	r.Use(otelgin.Middleware(cfg.ServiceName))

	// Custom middleware
	r.Use(middleware.RequestID())
	r.Use(logger.Middleware())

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

	authService := service.NewAuthService(
		userRepo,
		accountRepo,
	)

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
	r.POST("/register", authHandler.Register)

	// =========================
	// Protected Routes
	// =========================
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())

	api.GET("/accounts", accountHandler.FindAll)
	api.GET("/balance", accountHandler.Balance)

	api.GET("/history", transferHandler.History)

	api.POST("/topup", transferHandler.Topup)
	api.POST("/withdraw", transferHandler.Withdraw)
	api.POST("/transfer", transferHandler.Transfer)

	// =========================
	// ADMIN Routes
	// =========================
	admin := api.Group("/admin")
	admin.Use(middleware.RequireRole("ADMIN"))
	{
		admin.GET("/users", userHandler.FindAll)
	}

	return r
}
