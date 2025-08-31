package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/oyen-bright/goshop/pkg/config"
	"github.com/oyen-bright/goshop/pkg/database"
	"github.com/oyen-bright/goshop/pkg/jwt"
	"github.com/oyen-bright/goshop/pkg/logger"
	"github.com/oyen-bright/goshop/pkg/middleware"
	"github.com/oyen-bright/goshop/services/user-service/internal/handlers"
	"github.com/oyen-bright/goshop/services/user-service/internal/models"
	"github.com/oyen-bright/goshop/services/user-service/internal/repository"
	"github.com/oyen-bright/goshop/services/user-service/internal/service"
)

func main() {
	// Initialize logger
	logger.Init()
	log := logger.GetLogger()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config: ", err)
	}

	// Initialize database
	db, err := database.NewDatabase(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName+"_users")
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	defer db.Close()

	// Create tables
	if err := db.CreateTables(models.GetMigrations()); err != nil {
		log.Fatal("Failed to create tables: ", err)
	}

	// Initialize JWT service
	jwtService := jwt.NewJWTService(cfg.JWTSecret)

	// Initialize repository and service
	userRepo := repository.NewUserRepository(db.DB)
	userService := service.NewUserService(userRepo, jwtService)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService)

	// Initialize router
	r := gin.Default()
	r.Use(middleware.CORS())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "user-service"})
	})

	// Public routes
	r.POST("/register", userHandler.Register)
	r.POST("/login", userHandler.Login)

	// Protected routes
	protected := r.Group("/")
	protected.Use(middleware.JWTAuth(jwtService))
	{
		protected.GET("/profile", userHandler.GetProfile)
		protected.PUT("/profile", userHandler.UpdateProfile)
		protected.GET("/users/:id", userHandler.GetUserByID) // For other services
	}

	log.Info("User service starting on port ", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
