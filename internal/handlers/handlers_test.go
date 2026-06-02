package handlers

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/assessment/metering-system/internal/metering"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestConfig(t *testing.T) (*Config, string) {
	tempDir := t.TempDir()
	return &Config{
		RequestMeter: metering.NewRequestMeter(1000),
		StorageMeter: metering.NewStorageMeter(1024 * 1024),
		UploadDir:    tempDir,
	}, tempDir
}

func TestMetricsHandler_Success(t *testing.T) {
	config, _ := setupTestConfig(t)
	config.RequestMeter.Increment("/api/endpoint1")
	config.RequestMeter.Increment("/api/endpoint1")
	config.RequestMeter.Increment("/api/endpoint2")

	app := fiber.New()
	app.Get("/api/metrics", MetricsHandler(config))

	req, _ := http.NewRequest("GET", "/api/metrics", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(body), "total")
	assert.Contains(t, string(body), "limit")
}

func TestMetricsHandler_MethodNotAllowed(t *testing.T) {
	config, _ := setupTestConfig(t)

	app := fiber.New()
	app.Get("/api/metrics", MetricsHandler(config))

	req, _ := http.NewRequest("POST", "/api/metrics", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusMethodNotAllowed, resp.StatusCode)
}

func TestEndpoint1Handler_Success(t *testing.T) {
	config, _ := setupTestConfig(t)

	app := fiber.New()
	app.Post("/api/endpoint1", Endpoint1Handler(config))

	req, _ := http.NewRequest("POST", "/api/endpoint1", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(body), "success")
}

func TestEndpoint1Handler_MethodNotAllowed(t *testing.T) {
	config, _ := setupTestConfig(t)

	app := fiber.New()
	app.Post("/api/endpoint1", Endpoint1Handler(config))

	req, _ := http.NewRequest("GET", "/api/endpoint1", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusMethodNotAllowed, resp.StatusCode)
}

func TestUploadHandler_Success(t *testing.T) {
	config, tempDir := setupTestConfig(t)

	app := fiber.New()
	app.Post("/upload", UploadHandler(config))

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "test.txt")
	require.NoError(t, err)
	_, err = io.WriteString(part, "test content")
	require.NoError(t, err)
	writer.Close()

	req, _ := http.NewRequest("POST", "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	respBody, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(respBody), "uploaded successfully")

	// Verify file exists
	filePath := filepath.Join(tempDir, "test.txt")
	_, err = os.Stat(filePath)
	assert.NoError(t, err)

	// Verify storage meter updated
	assert.Greater(t, config.StorageMeter.GetUsed(), int64(0))
}

func TestUploadHandler_MethodNotAllowed(t *testing.T) {
	config, _ := setupTestConfig(t)

	app := fiber.New()
	app.Post("/upload", UploadHandler(config))

	req, _ := http.NewRequest("GET", "/upload", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusMethodNotAllowed, resp.StatusCode)
}

func TestUploadHandler_MissingFile(t *testing.T) {
	config, _ := setupTestConfig(t)

	app := fiber.New()
	app.Post("/upload", UploadHandler(config))

	req, _ := http.NewRequest("POST", "/upload", bytes.NewBuffer([]byte{}))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=test")

	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestUploadHandler_StorageLimitExceeded(t *testing.T) {
	config, _ := setupTestConfig(t)
	config.StorageMeter = metering.NewStorageMeter(10) // Very small limit

	app := fiber.New()
	app.Post("/upload", UploadHandler(config))

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "large.txt")
	require.NoError(t, err)
	_, err = io.WriteString(part, "this content is too large for the limit")
	require.NoError(t, err)
	writer.Close()

	req, _ := http.NewRequest("POST", "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusInsufficientStorage, resp.StatusCode)
	respBody, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(respBody), "limit exceeded")
}

func TestStorageHandler_Success(t *testing.T) {
	config, _ := setupTestConfig(t)
	config.StorageMeter.Add("file1.txt", 100)
	config.StorageMeter.Add("file2.txt", 200)

	app := fiber.New()
	app.Get("/storage", StorageHandler(config))

	req, _ := http.NewRequest("GET", "/storage", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(body), "used_bytes")
	assert.Contains(t, string(body), "limit_bytes")
	assert.Contains(t, string(body), "file1.txt")
	assert.Contains(t, string(body), "file2.txt")
}

func TestStorageHandler_MethodNotAllowed(t *testing.T) {
	config, _ := setupTestConfig(t)

	app := fiber.New()
	app.Get("/storage", StorageHandler(config))

	req, _ := http.NewRequest("POST", "/storage", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusMethodNotAllowed, resp.StatusCode)
}

func TestStorageHandler_Empty(t *testing.T) {
	config, _ := setupTestConfig(t)

	app := fiber.New()
	app.Get("/storage", StorageHandler(config))

	req, _ := http.NewRequest("GET", "/storage", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(body), "\"used_bytes\":0")
}

func TestHealthHandler_Success(t *testing.T) {
	app := fiber.New()
	app.Get("/health", HealthHandler())

	req, _ := http.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "OK", string(body))
}

func TestHealthHandler_MethodNotAllowed(t *testing.T) {
	app := fiber.New()
	app.Get("/health", HealthHandler())

	req, _ := http.NewRequest("POST", "/health", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusMethodNotAllowed, resp.StatusCode)
}

func TestUploadHandler_MultipleFiles(t *testing.T) {
	config, tempDir := setupTestConfig(t)

	app := fiber.New()
	app.Post("/upload", UploadHandler(config))

	// Upload first file
	body1 := &bytes.Buffer{}
	writer1 := multipart.NewWriter(body1)
	part1, _ := writer1.CreateFormFile("file", "file1.txt")
	io.WriteString(part1, "content1")
	writer1.Close()

	req1, _ := http.NewRequest("POST", "/upload", body1)
	req1.Header.Set("Content-Type", writer1.FormDataContentType())
	resp1, err := app.Test(req1)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp1.StatusCode)

	// Upload second file
	body2 := &bytes.Buffer{}
	writer2 := multipart.NewWriter(body2)
	part2, _ := writer2.CreateFormFile("file", "file2.txt")
	io.WriteString(part2, "content2")
	writer2.Close()

	req2, _ := http.NewRequest("POST", "/upload", body2)
	req2.Header.Set("Content-Type", writer2.FormDataContentType())
	resp2, err := app.Test(req2)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp2.StatusCode)

	// Verify both files exist
	assert.FileExists(t, filepath.Join(tempDir, "file1.txt"))
	assert.FileExists(t, filepath.Join(tempDir, "file2.txt"))

	// Verify total storage
	assert.Greater(t, config.StorageMeter.GetUsed(), int64(10))
}
