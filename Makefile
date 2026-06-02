.PHONY: all build run test test-race test-coverage clean fmt vet help

# Binary name
BINARY_NAME=metering-server
BIN_DIR=bin

# Go commands
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet

all: test build

## build: Build the binary
build:
	@echo "Building..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) -o $(BIN_DIR)/$(BINARY_NAME) cmd/server/main.go
	@echo "Build complete: $(BIN_DIR)/$(BINARY_NAME)"

## run: Run the application without building
run:
	@echo "Running application..."
	$(GORUN) cmd/server/main.go

## test: Run all tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

## test-race: Run tests with race detection
test-race:
	@echo "Running tests with race detector..."
	$(GOTEST) -race -v ./...

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -coverprofile=coverage.out ./...
	@echo "Coverage report generated: coverage.out"
	@echo "View with: go tool cover -html=coverage.out"

## fmt: Format all Go files
fmt:
	@echo "Formatting code..."
	$(GOFMT) ./...

## vet: Run go vet
vet:
	@echo "Running go vet..."
	$(GOVET) ./...

## clean: Remove binary and uploads
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)
	@rm -rf uploads
	@rm -f coverage.out
	@echo "Clean complete"

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

## help: Show this help message
help:
	@echo "Available targets:"
	@echo "  make build          - Build the binary"
	@echo "  make run            - Run without building"
	@echo "  make test           - Run all tests"
	@echo "  make test-race      - Run tests with race detection"
	@echo "  make test-coverage  - Run tests with coverage"
	@echo "  make fmt            - Format code"
	@echo "  make vet            - Run go vet"
	@echo "  make clean          - Remove binary and uploads"
	@echo "  make deps           - Download dependencies"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-up      - Start services with Docker Compose"
	@echo "  make docker-down    - Stop services"
	@echo "  make docker-logs    - View service logs"
	@echo "  make help           - Show this help"

## docker-build: Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker-compose build

## docker-up: Start services with Docker Compose
docker-up:
	@echo "Starting services..."
	docker-compose up -d
	@echo "Services started. Access at http://localhost:5656"
	@echo "View logs with: make docker-logs"

## docker-down: Stop and remove containers
docker-down:
	@echo "Stopping services..."
	docker-compose down

## docker-logs: View service logs
docker-logs:
	docker-compose logs -f

## docker-restart: Restart services
docker-restart: docker-down docker-up
