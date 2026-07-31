package main

import (
	"context"
	"log"

	"github.com/yudhabem/banking-demo/internal/config"
	"github.com/yudhabem/banking-demo/internal/database"
	"github.com/yudhabem/banking-demo/internal/logger"
	"github.com/yudhabem/banking-demo/internal/router"
	"github.com/yudhabem/banking-demo/internal/telemetry"
)

func main() {
	logger.Init()

	cfg := config.Load()

	// Initialize OpenTelemetry
	shutdown, err := telemetry.Init(
		cfg.ServiceName,
		cfg.OTLPEndpoint,
	)
	if err != nil {
		log.Fatalf("failed to initialize OpenTelemetry: %v", err)
	}
	defer func() {
		if err := shutdown(context.Background()); err != nil {
			logger.Log.Error("failed to shutdown OpenTelemetry", "error", err)
		}
	}()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := router.SetupRouter(cfg, db)

	logger.Log.Info(
		"banking-demo started",
		"port", cfg.AppPort,
	)

	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
