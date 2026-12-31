package handlers

import (
	"errors"
	"log"

	"github.com/gin-gonic/gin"

	"backend/internal/helpers" // ⭐ BARU
	"backend/internal/models"
	"backend/internal/services"
)

type AuthHandler struct {
	service *services.AuthService
}

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

// Login menangani POST /api/auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.Error(c, 400, "Username dan password wajib diisi") // ✏️ DIUBAH
		return
	}

	token, user, err := h.service.Login(req.Username, req.Password)
	if errors.Is(err, services.ErrInvalidLogin) {
		helpers.Error(c, 401, err.Error()) // ✏️ DIUBAH
		return
	}
	if err != nil {
		log.Println("Login gagal:", err)
		helpers.Error(c, 500, "Terjadi kesalahan pada server") // ✏️ DIUBAH
		return
	}

	helpers.Success(c, 200, "Login berhasil", gin.H{"token": token, "user": user}) // ✏️ DIUBAH
}

// Me menangani GET /api/auth/me.
func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetInt("user_id")

	user, err := h.service.GetCurrentUser(userID)
	if errors.Is(err, services.ErrUserNotFound) {
		helpers.Error(c, 404, err.Error())
		return
	}
	if err != nil {
		log.Println("Ambil user gagal:", err)
		helpers.Error(c, 500, "Terjadi kesalahan pada server")
		return
	}

	helpers.Success(c, 200, "Data user berhasil diambil", user)
}
