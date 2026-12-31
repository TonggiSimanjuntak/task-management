package handlers

import (
	"github.com/gin-gonic/gin"

	"backend/internal/services"
)

type HealthHandler struct {
	service *services.HealthService
}

func NewHealthHandler(service *services.HealthService) *HealthHandler {
	return &HealthHandler{service: service}
}

// Check menjawab status server dan database.
func (h *HealthHandler) Check(c *gin.Context) {
	if err := h.service.Check(); err != nil {
		c.JSON(500, gin.H{"success": false, "message": "Database tidak terhubung", "data": nil})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Server dan database berjalan", "data": nil})
}
