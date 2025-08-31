package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/oyen-bright/goshop/pkg/config"
	"github.com/oyen-bright/goshop/pkg/database"
	"github.com/oyen-bright/goshop/pkg/events"
	"github.com/oyen-bright/goshop/pkg/jwt"
	"github.com/oyen-bright/goshop/pkg/logger"
	"github.com/oyen-bright/goshop/pkg/middleware"
	"github.com/oyen-bright/goshop/services/order-service/internal/handlers"
	"github.com/oyen-bright/goshop/services/order-service/internal/models"
	"github.com/oyen-bright/goshop/services/order-service/internal/repository"
	"github.com/oyen-bright/goshop/services/order-service/internal/service"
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
	db, err := database.NewDatabase(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName+"_orders")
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

	// Initialize event publisher
	eventPublisher, err := events.NewEventPublisher(cfg.NATSUrl)
	if err != nil {
		log.Fatal("Failed to connect to NATS: ", err)
	}
	defer eventPublisher.Close()

	// Initialize repository and service
	orderRepo := repository.NewOrderRepository(db.DB)
	orderService := service.NewOrderService(orderRepo, eventPublisher)

	// Initialize handlers
	orderHandler := handlers.NewOrderHandler(orderService)

	// Initialize router
	r := gin.Default()
	r.Use(middleware.CORS())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "order-service"})
	})

	// Protected routes
	protected := r.Group("/")
	protected.Use(middleware.JWTAuth(jwtService))
	{
		protected.POST("/orders", orderHandler.CreateOrder)
		protected.GET("/orders", orderHandler.GetUserOrders)
		protected.GET("/orders/:id", orderHandler.GetOrderByID)
		protected.PUT("/orders/:id/status", orderHandler.UpdateOrderStatus)
	}

	// Internal routes (for other services)
	internal := r.Group("/internal")
	{
		internal.GET("/orders/user/:user_id", orderHandler.GetOrdersByUserID)
	}

	log.Info("Order service starting on port ", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
