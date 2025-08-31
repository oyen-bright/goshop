# GoShop Makefile

.PHONY: help build test clean docker-build docker-up docker-down docker-logs dev-setup

# Default target
help:
	@echo "GoShop - Microservices E-commerce Backend"
	@echo ""
	@echo "Available commands:"
	@echo "  build          Build all services"
	@echo "  test           Run all tests"
	@echo "  test-unit      Run unit tests"
	@echo "  test-integration Run integration tests"
	@echo "  clean          Clean build artifacts"
	@echo "  docker-build   Build Docker images"
	@echo "  docker-up      Start all services with Docker Compose"
	@echo "  docker-down    Stop all services"
	@echo "  docker-logs    View logs from all services"
	@echo "  dev-setup      Set up development environment"
	@echo "  run-user       Run user service locally"
	@echo "  run-product    Run product service locally"
	@echo "  run-order      Run order service locally"
	@echo "  run-notification Run notification service locally"
	@echo "  run-gateway    Run API gateway locally"
	@echo "  fmt            Format Go code"
	@echo "  lint           Run linter"
	@echo "  deps           Download dependencies"

# Build all services
build:
	@echo "Building all services..."
	@go build -o bin/user-service ./services/user-service
	@go build -o bin/product-service ./services/product-service
	@go build -o bin/order-service ./services/order-service
	@go build -o bin/notification-service ./services/notification-service
	@go build -o bin/api-gateway ./services/api-gateway
	@echo "Build complete!"

# Run tests
test: test-unit test-integration

test-unit:
	@echo "Running unit tests..."
	@go test -v ./services/*/internal/...

test-integration:
	@echo "Running integration tests..."
	@go test -v ./tests/...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@go clean ./...

# Docker commands
docker-build:
	@echo "Building Docker images..."
	@docker-compose build

docker-up:
	@echo "Starting all services with Docker Compose..."
	@docker-compose up -d
	@echo "Services started! Check status with 'make docker-logs'"

docker-down:
	@echo "Stopping all services..."
	@docker-compose down

docker-logs:
	@docker-compose logs -f

# Development setup
dev-setup:
	@echo "Setting up development environment..."
	@cp .env.example .env
	@echo "Environment file created. Please edit .env with your settings."
	@go mod download
	@echo "Dependencies downloaded."
	@echo "Start infrastructure: make docker-infrastructure"
	@echo "Then run services individually or use 'make docker-up'"

docker-infrastructure:
	@echo "Starting infrastructure services (databases and NATS)..."
	@docker-compose up -d postgres-users postgres-products postgres-orders nats

# Run individual services locally
run-user:
	@echo "Running User Service on port 8080..."
	@cd services/user-service && go run main.go

run-product:
	@echo "Running Product Service on port 8081..."
	@cd services/product-service && PORT=8081 go run main.go

run-order:
	@echo "Running Order Service on port 8082..."
	@cd services/order-service && PORT=8082 go run main.go

run-notification:
	@echo "Running Notification Service on port 8083..."
	@cd services/notification-service && PORT=8083 go run main.go

run-gateway:
	@echo "Running API Gateway on port 8000..."
	@cd services/api-gateway && PORT=8000 go run main.go

# Code quality
fmt:
	@echo "Formatting Go code..."
	@go fmt ./...

lint:
	@echo "Running linter..."
	@golangci-lint run

# Dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

# Database operations
db-migrate:
	@echo "Running database migrations..."
	@echo "Migrations are automatically run when services start"

# Health checks
health-check:
	@echo "Checking service health..."
	@curl -f http://localhost:8000/health && echo "✓ API Gateway healthy" || echo "✗ API Gateway unhealthy"
	@curl -f http://localhost:8080/health && echo "✓ User Service healthy" || echo "✗ User Service unhealthy"
	@curl -f http://localhost:8081/health && echo "✓ Product Service healthy" || echo "✗ Product Service unhealthy"
	@curl -f http://localhost:8082/health && echo "✓ Order Service healthy" || echo "✗ Order Service unhealthy"
	@curl -f http://localhost:8083/health && echo "✓ Notification Service healthy" || echo "✗ Notification Service unhealthy"

# Demo data
demo-data:
	@echo "Creating demo data..."
	@./scripts/create-demo-data.sh

# Production deployment
deploy-prod:
	@echo "Deploying to production..."
	@docker-compose -f docker-compose.yml up -d

# Backup
backup-db:
	@echo "Backing up databases..."
	@mkdir -p backups
	@docker exec goshop_postgres-users_1 pg_dump -U postgres goshop_users > backups/users_$(shell date +%Y%m%d_%H%M%S).sql
	@docker exec goshop_postgres-products_1 pg_dump -U postgres goshop_products > backups/products_$(shell date +%Y%m%d_%H%M%S).sql
	@docker exec goshop_postgres-orders_1 pg_dump -U postgres goshop_orders > backups/orders_$(shell date +%Y%m%d_%H%M%S).sql
