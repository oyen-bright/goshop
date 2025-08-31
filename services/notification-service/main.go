package main

import (
	"encoding/json"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/oyen-bright/goshop/pkg/config"
	"github.com/oyen-bright/goshop/pkg/events"
	"github.com/oyen-bright/goshop/pkg/logger"
	"github.com/oyen-bright/goshop/pkg/middleware"
	"github.com/oyen-bright/goshop/services/notification-service/internal/service"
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

	// Initialize event subscriber
	eventSubscriber, err := events.NewEventSubscriber(cfg.NATSUrl)
	if err != nil {
		log.Fatal("Failed to connect to NATS: ", err)
	}
	defer eventSubscriber.Close()

	// Initialize notification service
	notificationService := service.NewNotificationService()

	// Subscribe to events
	err = eventSubscriber.Subscribe("order.created", func(data []byte) {
		var event events.OrderCreatedEvent
		if err := json.Unmarshal(data, &event); err != nil {
			log.Error("Failed to unmarshal order created event: ", err)
			return
		}

		if err := notificationService.HandleOrderCreated(event); err != nil {
			log.Error("Failed to handle order created event: ", err)
		}
	})
	if err != nil {
		log.Fatal("Failed to subscribe to order.created: ", err)
	}

	// Initialize HTTP server for health checks
	r := gin.Default()
	r.Use(middleware.CORS())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "notification-service"})
	})

	// Start HTTP server in a goroutine
	go func() {
		log.Info("Notification service HTTP server starting on port ", cfg.Port)
		if err := http.ListenAndServe(":"+cfg.Port, r); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start HTTP server: ", err)
		}
	}()

	log.Info("Notification service started and listening for events...")

	// Wait for interrupt signal to gracefully shut down
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Notification service shutting down...")
}
