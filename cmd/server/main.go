package main

import (
	"log"
	"os"

	"github.com/assessment/metering-system/internal/handlers"
	"github.com/assessment/metering-system/internal/metering"
	"github.com/assessment/metering-system/internal/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

const (
	// DefaultPort is the default server port
	DefaultPort = "5656"

	// RequestLimit is the maximum number of API requests allowed
	RequestLimit = 1000

	// StorageLimit is the maximum storage in bytes (1GB)
	StorageLimit = 1024 * 1024 * 1024

	// UploadDir is the directory for uploaded files
	UploadDir = "./uploads"
)

func main() {
	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = DefaultPort
	}

	// Initialize meters
	requestMeter := metering.NewRequestMeter(RequestLimit)
	storageMeter := metering.NewStorageMeter(StorageLimit)

	// Create upload directory if it doesn't exist
	uploadDir := UploadDir
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatalf("Failed to create upload directory: %v", err)
	}

	// Handler configuration
	handlerConfig := &handlers.Config{
		RequestMeter: requestMeter,
		StorageMeter: storageMeter,
		UploadDir:    uploadDir,
	}

	// Middleware configuration
	meteringConfig := &middleware.MeteringConfig{
		RequestMeter: requestMeter,
		StorageMeter: storageMeter,
	}

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:               "Metering System v1.0",
		DisableStartupMessage: false,
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(logger.New())

	// Health check (no metering)
	app.Get("/health", handlers.HealthHandler())

	// API endpoints with metering middleware
	app.Get("/api/metrics",
		middleware.RequestMetering(meteringConfig),
		handlers.MetricsHandler(handlerConfig),
	)

	app.Post("/api/endpoint1",
		middleware.RequestMetering(meteringConfig),
		handlers.Endpoint1Handler(handlerConfig),
	)

	// Storage endpoints with metering middleware
	app.Post("/upload",
		middleware.RequestMetering(meteringConfig),
		middleware.StorageCheck(meteringConfig),
		handlers.UploadHandler(handlerConfig),
	)

	app.Get("/storage",
		middleware.RequestMetering(meteringConfig),
		handlers.StorageHandler(handlerConfig),
	)

	// Start server
	addr := ":" + port
	log.Printf("Starting metering system server on %s", addr)
	log.Printf("Request limit: %d requests", RequestLimit)
	log.Printf("Storage limit: %d bytes (%.2f GB)", StorageLimit, float64(StorageLimit)/(1024*1024*1024))
	log.Printf("Upload directory: %s", uploadDir)

	if err := app.Listen(addr); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
