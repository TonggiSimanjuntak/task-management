package handlers

import (
	"log"

	"github.com/gin-gonic/gin"

	"backend/internal/helpers"
	"backend/internal/services"
)

type UserHandler struct {
	service *services.UserService
}

func NewUserHandler(service *services.UserService) *UserHandler {
	return &UserHandler{service: service}
}

// List menangani GET /api/users.
func (h *UserHandler) List(c *gin.Context) {
	users, err := h.service.GetAll()
	if err != nil {
		log.Println("Ambil daftar user gagal:", err)
		helpers.Error(c, 500, "Terjadi kesalahan pada server")
		return
	}

	helpers.Success(c, 200, "Daftar user berhasil diambil", users)
}
