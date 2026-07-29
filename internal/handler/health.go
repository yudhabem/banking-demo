package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yudhabem/banking-demo/internal/config"
)

type HealthHandler struct {
	Config *config.Config
}

func NewHealthHandler(cfg *config.Config) *HealthHandler {
	return &HealthHandler{
		Config: cfg,
	}
}

func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "UP",
		"app":    h.Config.AppName,
	})
}
