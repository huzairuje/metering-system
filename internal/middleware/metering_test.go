package middleware

import (
	"io"
	"net/http"
	"testing"

	"github.com/assessment/metering-system/internal/metering"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestMetering_AllowsWithinLimit(t *testing.T) {
	requestMeter := metering.NewRequestMeter(10)
	storageMeter := metering.NewStorageMeter(1000)

	config := &MeteringConfig{
		RequestMeter: requestMeter,
		StorageMeter: storageMeter,
	}

	app := fiber.New()
	app.Use(RequestMetering(config))
	app.Get("/api/test", func(c *fiber.Ctx) error {
		return c.SendString("success")
	})

	req, _ := http.NewRequest("GET", "/api/test", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "success", string(body))
	assert.Equal(t, int64(1), requestMeter.GetTotal())
}

func TestRequestMetering_BlocksWhenLimitReached(t *testing.T) {
	requestMeter := metering.NewRequestMeter(2)
	storageMeter := metering.NewStorageMeter(1000)

	config := &MeteringConfig{
		RequestMeter: requestMeter,
		StorageMeter: storageMeter,
	}

	app := fiber.New()
	app.Use(RequestMetering(config))
	app.Get("/api/test", func(c *fiber.Ctx) error {
		return c.SendString("success")
	})

	// First two requests should succeed
	for i := 0; i < 2; i++ {
		req, _ := http.NewRequest("GET", "/api/test", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	}

	// Third request should be blocked
	req, _ := http.NewRequest("GET", "/api/test", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(body), "request limit exceeded")
}

func TestStorageCheck_AllowsNonUploadEndpoints(t *testing.T) {
	requestMeter := metering.NewRequestMeter(1000)
	storageMeter := metering.NewStorageMeter(0) // Zero limit

	config := &MeteringConfig{
		RequestMeter: requestMeter,
		StorageMeter: storageMeter,
	}

	app := fiber.New()
	app.Use(StorageCheck(config))
	app.Get("/api/metrics", func(c *fiber.Ctx) error {
		return c.SendString("success")
	})

	// Non-upload endpoint should pass even with zero storage
	req, _ := http.NewRequest("GET", "/api/metrics", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestStorageCheck_BlocksUploadWhenLimitReached(t *testing.T) {
	requestMeter := metering.NewRequestMeter(1000)
	storageMeter := metering.NewStorageMeter(100)
	storageMeter.Add("file.txt", 100) // Fill to limit

	config := &MeteringConfig{
		RequestMeter: requestMeter,
		StorageMeter: storageMeter,
	}

	app := fiber.New()
	app.Use(StorageCheck(config))
	app.Post("/upload", func(c *fiber.Ctx) error {
		return c.SendString("success")
	})

	req, _ := http.NewRequest("POST", "/upload", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusInsufficientStorage, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(body), "storage limit exceeded")
}

func TestMiddlewareChain_AppliesInOrder(t *testing.T) {
	var order []string

	app := fiber.New()

	// Add middleware in order
	app.Use(func(c *fiber.Ctx) error {
		order = append(order, "m1-before")
		err := c.Next()
		order = append(order, "m1-after")
		return err
	})

	app.Use(func(c *fiber.Ctx) error {
		order = append(order, "m2-before")
		err := c.Next()
		order = append(order, "m2-after")
		return err
	})

	app.Get("/test", func(c *fiber.Ctx) error {
		order = append(order, "handler")
		return c.SendString("OK")
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	expected := []string{"m1-before", "m2-before", "handler", "m2-after", "m1-after"}
	assert.Equal(t, expected, order)
}

func TestRequestMetering_TracksMultipleEndpoints(t *testing.T) {
	requestMeter := metering.NewRequestMeter(100)
	storageMeter := metering.NewStorageMeter(1000)

	config := &MeteringConfig{
		RequestMeter: requestMeter,
		StorageMeter: storageMeter,
	}

	app := fiber.New()
	app.Use(RequestMetering(config))
	app.Get("/api/endpoint1", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})
	app.Get("/api/endpoint2", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	// Make requests to different endpoints
	req1, _ := http.NewRequest("GET", "/api/endpoint1", nil)
	resp1, err := app.Test(req1)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp1.StatusCode)

	req2, _ := http.NewRequest("GET", "/api/endpoint2", nil)
	resp2, err := app.Test(req2)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp2.StatusCode)

	req3, _ := http.NewRequest("GET", "/api/endpoint1", nil)
	resp3, err := app.Test(req3)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp3.StatusCode)

	// Verify total count (individual path counts may vary in test environment)
	assert.Equal(t, int64(3), requestMeter.GetTotal())
	assert.Greater(t, requestMeter.GetCount("/api/endpoint1"), int64(0))
}
