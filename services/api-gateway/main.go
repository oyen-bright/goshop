package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/oyen-bright/goshop/pkg/config"
	"github.com/oyen-bright/goshop/pkg/jwt"
	"github.com/oyen-bright/goshop/pkg/logger"
	"github.com/oyen-bright/goshop/pkg/middleware"
	"github.com/oyen-bright/goshop/services/api-gateway/internal/handlers"
	"github.com/oyen-bright/goshop/services/api-gateway/internal/proxy"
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

	// Initialize JWT service
	jwtService := jwt.NewJWTService(cfg.JWTSecret)

	// Initialize service proxy
	serviceProxy := proxy.NewServiceProxy()

	// Initialize handlers
	gatewayHandler := handlers.NewGatewayHandler(serviceProxy)

	// Initialize router
	r := gin.Default()
	r.Use(middleware.CORS())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy", 
			"service": "api-gateway",
			"version": "1.0.0",
		})
	})

	// API version group
	v1 := r.Group("/api/v1")

	// User service routes (public)
	userPublic := v1.Group("/auth")
	{
		userPublic.POST("/register", gatewayHandler.ProxyToUserService)
		userPublic.POST("/login", gatewayHandler.ProxyToUserService)
	}

	// User service routes (protected)
	userProtected := v1.Group("/users")
	userProtected.Use(middleware.JWTAuth(jwtService))
	{
		userProtected.GET("/profile", gatewayHandler.ProxyToUserService)
		userProtected.PUT("/profile", gatewayHandler.ProxyToUserService)
	}

	// Product service routes (public)
	productPublic := v1.Group("/products")
	{
		productPublic.GET("", gatewayHandler.ProxyToProductService)
		productPublic.GET("/:id", gatewayHandler.ProxyToProductService)
		productPublic.GET("/search", gatewayHandler.ProxyToProductService)
	}

	// Product service routes (protected - admin)
	productProtected := v1.Group("/products")
	productProtected.Use(middleware.JWTAuth(jwtService))
	{
		productProtected.POST("", gatewayHandler.ProxyToProductService)
		productProtected.PUT("/:id", gatewayHandler.ProxyToProductService)
		productProtected.DELETE("/:id", gatewayHandler.ProxyToProductService)
		productProtected.PUT("/:id/stock", gatewayHandler.ProxyToProductService)
	}

	// Order service routes (protected)
	orderProtected := v1.Group("/orders")
	orderProtected.Use(middleware.JWTAuth(jwtService))
	{
		orderProtected.POST("", gatewayHandler.ProxyToOrderService)
		orderProtected.GET("", gatewayHandler.ProxyToOrderService)
		orderProtected.GET("/:id", gatewayHandler.ProxyToOrderService)
		orderProtected.PUT("/:id/status", gatewayHandler.ProxyToOrderService)
	}

	// Admin routes (protected)
	admin := v1.Group("/admin")
	admin.Use(middleware.JWTAuth(jwtService))
	{
		admin.GET("/orders", gatewayHandler.ProxyToOrderService)
		admin.GET("/orders/user/:user_id", gatewayHandler.ProxyToOrderService)
	}

	log.Info("API Gateway starting on port ", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
