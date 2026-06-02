package handlers

import (
	"os"
	"path/filepath"

	"github.com/assessment/metering-system/internal/metering"
	"github.com/gofiber/fiber/v2"
)

// Config holds dependencies for handlers
type Config struct {
	RequestMeter *metering.RequestMeter
	StorageMeter *metering.StorageMeter
	UploadDir    string
}

// MetricsResponse represents the response for /api/metrics
type MetricsResponse struct {
	Total    int64            `json:"total"`
	Limit    int64            `json:"limit"`
	Counts   map[string]int64 `json:"counts"`
	Exceeded bool             `json:"exceeded"`
}

// StorageResponse represents the response for /storage
type StorageResponse struct {
	Used      int64            `json:"used_bytes"`
	Limit     int64            `json:"limit_bytes"`
	Remaining int64            `json:"remaining_bytes"`
	Files     map[string]int64 `json:"files"`
	Exceeded  bool             `json:"exceeded"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse represents a generic success response
type SuccessResponse struct {
	Message string `json:"message"`
}

// MetricsHandler handles GET /api/metrics
func MetricsHandler(config *Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		response := MetricsResponse{
			Total:    config.RequestMeter.GetTotal(),
			Limit:    config.RequestMeter.GetLimit(),
			Counts:   config.RequestMeter.GetAllCounts(),
			Exceeded: config.RequestMeter.IsLimitReached(),
		}

		return c.JSON(response)
	}
}

// Endpoint1Handler handles POST /api/endpoint1
func Endpoint1Handler(config *Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.JSON(SuccessResponse{Message: "Request processed successfully"})
	}
}

// UploadHandler handles POST /upload
func UploadHandler(config *Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get file from form
		fileHeader, err := c.FormFile("file")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error: "Failed to get file: " + err.Error(),
			})
		}

		// Check if we can add this file
		fileSize := fileHeader.Size
		if !config.StorageMeter.CanAdd(fileSize) {
			return c.Status(fiber.StatusInsufficientStorage).JSON(ErrorResponse{
				Error: "storage limit exceeded",
			})
		}

		// Create upload directory if it doesn't exist
		if err := os.MkdirAll(config.UploadDir, 0755); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
				Error: "Failed to create upload directory: " + err.Error(),
			})
		}

		// Save file
		filename := filepath.Base(fileHeader.Filename)
		destPath := filepath.Join(config.UploadDir, filename)

		if err := c.SaveFile(fileHeader, destPath); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
				Error: "Failed to save file: " + err.Error(),
			})
		}

		// Add to storage meter
		if err := config.StorageMeter.Add(filename, fileSize); err != nil {
			os.Remove(destPath) // Clean up on error
			return c.Status(fiber.StatusInsufficientStorage).JSON(ErrorResponse{
				Error: err.Error(),
			})
		}

		response := fiber.Map{
			"message":  "File uploaded successfully",
			"filename": filename,
			"size":     fileSize,
		}
		return c.JSON(response)
	}
}

// StorageHandler handles GET /storage
func StorageHandler(config *Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		response := StorageResponse{
			Used:      config.StorageMeter.GetUsed(),
			Limit:     config.StorageMeter.GetLimit(),
			Remaining: config.StorageMeter.GetRemainingSpace(),
			Files:     config.StorageMeter.GetAllFiles(),
			Exceeded:  config.StorageMeter.IsLimitReached(),
		}

		return c.JSON(response)
	}
}

// HealthHandler handles GET /health
func HealthHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.SendString("OK")
	}
}
