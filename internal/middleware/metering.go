package middleware

import (
	"github.com/assessment/metering-system/internal/metering"
	"github.com/gofiber/fiber/v2"
)

// MeteringConfig holds middleware dependencies
type MeteringConfig struct {
	RequestMeter *metering.RequestMeter
	StorageMeter *metering.StorageMeter
}

// RequestMetering is middleware that tracks requests and enforces limits
func RequestMetering(config *MeteringConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Check if request limit is already reached before processing
		if config.RequestMeter.IsLimitReached() {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "request limit exceeded",
			})
		}

		// Increment request counter
		err := config.RequestMeter.Increment(c.Path())
		if err != nil {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "request limit exceeded",
			})
		}

		// Continue to next handler
		return c.Next()
	}
}

// StorageCheck is middleware that checks storage limits for upload endpoints
func StorageCheck(config *MeteringConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Only check storage for upload endpoints
		if c.Path() == "/upload" && c.Method() == "POST" {
			if config.StorageMeter.IsLimitReached() {
				return c.Status(fiber.StatusInsufficientStorage).JSON(fiber.Map{
					"error": "storage limit exceeded",
				})
			}
		}

		// Continue to next handler
		return c.Next()
	}
}
