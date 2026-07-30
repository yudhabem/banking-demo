package main

import (
	"log"

	"github.com/yudhabem/banking-demo/internal/config"
	"github.com/yudhabem/banking-demo/internal/database"
	"github.com/yudhabem/banking-demo/internal/logger"
	"github.com/yudhabem/banking-demo/internal/router"
)

func main() {
	logger.Init()

	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := router.SetupRouter(db)

	logger.Log.Info("banking-demo started",
		"port", 8080,
	)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
