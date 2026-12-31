package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/handlers"
	"backend/internal/middlewares" // ⭐ BARU
	"backend/internal/repositories"
	"backend/internal/services"
)

// Setup menyiapkan semua handler dan mendaftarkan route.
func Setup(db *pgxpool.Pool, jwtSecret string) *gin.Engine {
	// Repository
	healthRepo := repositories.NewHealthRepository(db)
	userRepo := repositories.NewUserRepository(db)

	// Service
	healthService := services.NewHealthService(healthRepo)
	authService := services.NewAuthService(userRepo, jwtSecret)
	userService := services.NewUserService(userRepo)

	// Handler
	healthHandler := handlers.NewHealthHandler(healthService)
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)

	r := gin.Default()
	api := r.Group("/api")

	// Route publik (tanpa token)
	api.GET("/health", healthHandler.Check)
	api.POST("/auth/login", authHandler.Login)

	// ⭐ BARU — Route terlindungi (wajib token)
	protected := api.Group("")
	protected.Use(middlewares.Auth(jwtSecret))
	protected.GET("/auth/me", authHandler.Me)
	protected.GET("/users", userHandler.List)

	return r
}
