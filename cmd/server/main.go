package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/yudhabem/banking-demo/internal/config"
)

func main() {

	cfg := config.Load()

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "UP",
			"app":    cfg.AppName,
		})
	})

	log.Printf("Application : %s", cfg.AppName)
	log.Printf("Listening on :%s", cfg.AppPort)

	r.Run(":" + cfg.AppPort)
}
