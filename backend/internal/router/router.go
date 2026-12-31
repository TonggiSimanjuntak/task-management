package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/handlers"
	"backend/internal/middlewares" // ⭐ BARU
	"backend/internal/repositories"
	"backend/internal/services"
)

// Setup menyiapkan semua handler dan mendaftarkan route.
func Setup(db *pgxpool.Pool, jwtSecret string, frontendURL string) *gin.Engine {
	// Repository
	healthRepo := repositories.NewHealthRepository(db)
	userRepo := repositories.NewUserRepository(db)
	taskRepo := repositories.NewTaskRepository(db)

	// Service
	healthService := services.NewHealthService(healthRepo)
	authService := services.NewAuthService(userRepo, jwtSecret)
	userService := services.NewUserService(userRepo)
	taskService := services.NewTaskService(taskRepo, userRepo)

	// Handler
	healthHandler := handlers.NewHealthHandler(healthService)
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	taskHandler := handlers.NewTaskHandler(taskService)

	r := gin.Default()

	// ⭐ BARU — izinkan frontend memanggil API (blok ini sampai "}))")
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{frontendURL},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowHeaders: []string{"Content-Type", "Authorization"},
	}))

	api := r.Group("/api")

	// Route publik (tanpa token)
	api.GET("/health", healthHandler.Check)
	api.POST("/auth/login", authHandler.Login)

	// ⭐ BARU — Route terlindungi (wajib token)
	protected := api.Group("")
	protected.Use(middlewares.Auth(jwtSecret))
	protected.GET("/auth/me", authHandler.Me)
	protected.GET("/users", userHandler.List)
	protected.GET("/tasks", taskHandler.List)
	protected.GET("/tasks/:id", taskHandler.Detail)
	protected.POST("/tasks", taskHandler.Create)
	protected.PUT("/tasks/:id", taskHandler.Update)
	protected.PATCH("/tasks/:id/status", taskHandler.UpdateStatus)
	protected.DELETE("/tasks/:id", taskHandler.Delete)

	return r
}
