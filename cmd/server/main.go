package main

import (
	"log"

	"github.com/yudhabem/banking-demo/internal/config"
	"github.com/yudhabem/banking-demo/internal/database"
	"github.com/yudhabem/banking-demo/internal/router"
)

func main() {

	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := router.Setup(cfg,db)

	log.Printf("Application : %s", cfg.AppName)
	log.Printf("Listening on :%s", cfg.AppPort)

	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
