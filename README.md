# Metering System - API Request and Storage Tracking

A concurrent-safe metering system for tracking API requests and file storage with configurable limits. Built with Go to handle 10,000+ concurrent requests.

## Features

- **Request Metering**: Track API requests across multiple endpoints with a global limit (1,000 requests)
- **Storage Metering**: Monitor file uploads and enforce storage limits (1GB)
- **Concurrency-Safe**: Uses `sync.RWMutex` for thread-safe operations
- **Automatic Limit Enforcement**: Rejects requests and uploads when limits are exceeded
- **RESTful API**: Clean HTTP endpoints with proper status codes
- **Comprehensive Testing**: Unit and integration tests with race detection
- **Zero Dependencies**: Uses only Go standard library for core functionality

## Requirements

- Go 1.21 or higher
- Unix-like OS (Linux, macOS) or Windows

## Installation

```bash
# Clone or extract the project
cd metering-system

# Download dependencies
go mod download

# Verify installation
go version
```

## Quick Start

### Run the Application

```bash
# Clone or extract the project
cd metering-system

# Download dependencies
go mod download

# Verify installation
go version
```

### Running Locally

```bash
# Run from project root
go run cmd/server/main.go

# Or build and run
make build
./bin/metering-server

# Server starts on http://localhost:5656
```

### Running with Docker

**Prerequisites:**
- Docker and Docker Compose installed
- Docker daemon running

**Quick Start:**

```bash
# Build and start the service
make docker-up
# or
docker-compose up -d

# View logs
make docker-logs
# or
docker-compose logs -f

# Stop the service
make docker-down
# or
docker-compose down
```

**Docker Features:**
- ✅ Multi-stage build for minimal image size
- ✅ Health checks every 30 seconds
- ✅ Non-root user for security
- ✅ Persistent storage via volume mounting
- ✅ Auto-restart on failure

**Access the service:**
- Application: http://localhost:5656
- Health: http://localhost:5656/health
- Metrics: http://localhost:5656/api/metrics

**Docker Commands:**
```bash
make docker-build    # Build Docker image
make docker-up       # Start services
make docker-down     # Stop services
make docker-logs     # View real-time logs
make docker-restart  # Restart services
```

### Environment Variables

```bash
PORT=5656  # Server port (default: 5656)
```

## API Endpoints

### 1. Health Check

```bash
GET /health

# Response: 200 OK
OK
```

### 2. Request Metrics

Get current request counts and limits.

```bash
GET /api/metrics

# Response: 200 OK
{
  "total": 42,
  "limit": 1000,
  "exceeded": false,
  "counts": {
    "/api/endpoint1": 30,
    "/api/metrics": 12
  }
}
```

### 3. Tracked Endpoint

Example endpoint that increments request counter.

```bash
POST /api/endpoint1

# Response: 200 OK
{
  "message": "Request processed successfully"
}

# When limit exceeded: 429 Too Many Requests
{
  "error": "request limit exceeded"
}
```

### 4. File Upload

Upload files with automatic storage tracking.

```bash
POST /upload
Content-Type: multipart/form-data

# Form field: "file" (binary)

# Response: 200 OK
{
  "message": "File uploaded successfully",
  "filename": "example.txt",
  "size": 1024
}

# When storage limit exceeded: 507 Insufficient Storage
{
  "error": "storage limit exceeded"
}
```

### 5. Storage Metrics

Get current storage usage and limits.

```bash
GET /storage

# Response: 200 OK
{
  "used_bytes": 524288,
  "limit_bytes": 1073741824,
  "remaining_bytes": 1073217536,
  "exceeded": false,
  "files": {
    "file1.txt": 100,
    "file2.pdf": 524188
  }
}
```

## Testing

### Run All Tests

```bash
# Run tests
make test

# Run tests with race detection
make test-race

# Run tests with coverage
make test-coverage

# View coverage in browser
go tool cover -html=coverage.out
```

### Load Testing

Test concurrent request handling:

```bash
# Using Apache Bench
ab -n 10000 -c 100 http://localhost:5656/api/endpoint1

# Using wrk
wrk -t4 -c100 -d30s http://localhost:5656/api/endpoint1
```

## Architecture

### Project Structure

```
metering-system/
├── cmd/server/main.go           # Application entry point
├── internal/
│   ├── metering/                # Core metering logic
│   │   ├── request_meter.go     # Request tracking
│   │   └── storage_meter.go     # Storage tracking
│   ├── handlers/                # HTTP handlers
│   │   └── handlers.go          # API endpoints
│   └── middleware/              # HTTP middleware
│       └── metering.go          # Metering middleware
├── uploads/                     # File storage directory
└── README.md
```

### Concurrency Design

- **RWMutex**: Separate read/write locks for request and storage meters
- **Multiple Readers**: Metrics retrieval doesn't block other reads
- **Single Writer**: Mutations are serialized per meter (not globally)
- **No Data Races**: All operations are thread-safe (verified with `-race`)

### Limit Enforcement

1. **Pre-check**: Middleware checks limits before handler execution
2. **Fail Fast**: Rejected requests don't consume resources
3. **Atomic**: Limit checks and counter increments are atomic
4. **Storage**: Files are cleaned up if storage meter update fails

## Design Decisions

### 1. In-Memory State
**Decision**: Store all metrics in memory (no database)  
**Rationale**: Keeps the assessment simple and focuses on concurrency patterns  
**Trade-off**: Data lost on restart; not suitable for distributed systems

### 2. RWMutex vs Channels
**Decision**: Use `sync.RWMutex` instead of channels for synchronization  
**Rationale**: Better performance for read-heavy operations (metrics retrieval)  
**Alternative**: Channels would serialize all access, reducing throughput

### 3. Global Limits
**Decision**: Single shared limit across all users  
**Rationale**: Simpler implementation for assessment purposes  
**Production**: Would need per-user/tenant limits

### 4. File Storage
**Decision**: Local filesystem storage in `./uploads` directory  
**Rationale**: Standard library support, simple implementation  
**Production**: Would use object storage (S3, GCS)

### 5. Middleware Ordering
**Decision**: Request metering → Storage check → Handler  
**Rationale**: Check general limits first, then endpoint-specific limits  
**Benefit**: Failed requests still count toward limit (prevents abuse)

## Known Limitations

1. **No Persistence**: Metrics reset on server restart
2. **Single Instance**: Cannot run multiple instances with shared state
3. **Local Storage**: Files stored on local filesystem only
4. **No Authentication**: No user isolation or API keys
5. **Global Limits**: All users share the same quotas
6. **No Time-Based Limits**: Only total limits, no rate limiting (e.g., requests/minute)
7. **No Cleanup**: Uploaded files remain indefinitely

## Development

### Build

```bash
make build        # Build binary
make run          # Run without building
make clean        # Remove binary and uploads
```

### Code Quality

```bash
make fmt          # Format code
make lint         # Run golangci-lint (if installed)
make vet          # Run go vet
```

## Configuration

Edit constants in `cmd/server/main.go`:

```go
const (
    RequestLimit = 1000                  // Max API requests
    StorageLimit = 1024 * 1024 * 1024   // 1GB in bytes
    UploadDir    = "./uploads"          // File storage path
)
```

## Production Considerations

For production deployment, consider:

1. **Persistence**: Add Redis or PostgreSQL for state
2. **Distributed**: Use distributed counters (Redis, Memcached)
3. **Object Storage**: Replace local filesystem with S3/GCS
4. **Authentication**: Add API keys and user management
5. **Rate Limiting**: Implement time-window based throttling
6. **Observability**: Add metrics, logging, tracing
7. **Graceful Shutdown**: Handle in-flight requests on shutdown
8. **Configuration**: Use environment variables or config files

## License

MIT License - Free for assessment and educational purposes.
