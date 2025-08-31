package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/oyen-bright/goshop/pkg/config"
	"github.com/oyen-bright/goshop/pkg/database"
	"github.com/oyen-bright/goshop/pkg/jwt"
	"github.com/oyen-bright/goshop/pkg/logger"
	"github.com/oyen-bright/goshop/pkg/middleware"
	"github.com/oyen-bright/goshop/services/product-service/internal/handlers"
	"github.com/oyen-bright/goshop/services/product-service/internal/models"
	"github.com/oyen-bright/goshop/services/product-service/internal/repository"
	"github.com/oyen-bright/goshop/services/product-service/internal/service"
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
	db, err := database.NewDatabase(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName+"_products")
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
	productRepo := repository.NewProductRepository(db.DB)
	productService := service.NewProductService(productRepo)

	// Initialize handlers
	productHandler := handlers.NewProductHandler(productService)

	// Initialize router
	r := gin.Default()
	r.Use(middleware.CORS())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "product-service"})
	})

	// Public routes
	r.GET("/products", productHandler.GetProducts)
	r.GET("/products/:id", productHandler.GetProductByID)
	r.GET("/products/search", productHandler.SearchProducts)

	// Protected routes (admin only for now)
	protected := r.Group("/")
	protected.Use(middleware.JWTAuth(jwtService))
	{
		protected.POST("/products", productHandler.CreateProduct)
		protected.PUT("/products/:id", productHandler.UpdateProduct)
		protected.DELETE("/products/:id", productHandler.DeleteProduct)
		protected.PUT("/products/:id/stock", productHandler.UpdateStock)
	}

	// Internal routes (for other services)
	internal := r.Group("/internal")
	{
		internal.GET("/products/:id/stock", productHandler.CheckStock)
		internal.PUT("/products/:id/reduce-stock", productHandler.ReduceStock)
	}

	log.Info("Product service starting on port ", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
