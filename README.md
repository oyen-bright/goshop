# GoShop - Microservices E-commerce Backend

A complete microservices-based e-commerce backend built with Go, demonstrating modern distributed system architecture with inter-service communication, event-driven patterns, and containerization.

## Overview & Goals

GoShop is designed as a learning and demonstration project showcasing:

- **Microservices Architecture**: Independent, scalable services with clear boundaries
- **Event-Driven Communication**: Asynchronous messaging with NATS
- **Inter-Service Communication**: REST APIs for synchronous service calls
- **Database Per Service**: Data isolation and service autonomy
- **Containerization**: Docker and Docker Compose for easy deployment
- **JWT Authentication**: Stateless authentication across services
- **Clean Architecture**: Maintainable, testable code structure

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     API Gateway                             │
│                    (Port 8000)                             │
│              Routes, Auth, CORS, Rate Limiting             │
└─────────────────┬───────────────────────────────────────────┘
                  │
         ┌────────┼────────┐
         │        │        │
         ▼        ▼        ▼
    ┌─────────┐ ┌─────────┐ ┌─────────┐
    │  User   │ │Product  │ │ Order   │
    │Service  │ │Service  │ │Service  │
    │(8080)   │ │(8081)   │ │(8082)   │
    └────┬────┘ └────┬────┘ └────┬────┘
         │           │           │
         ▼           ▼           ▼
    ┌─────────┐ ┌─────────┐ ┌─────────┐
    │   PG    │ │   PG    │ │   PG    │
    │ Users   │ │Products │ │ Orders  │
    └─────────┘ └─────────┘ └─────────┘
         │           │           │
         └───────────┼───────────┘
                     │
                ┌────▼────┐
                │  NATS   │
                │ (4222)  │
                └────┬────┘
                     │
                     ▼
              ┌─────────────┐
              │Notification │
              │  Service    │
              │   (8083)    │
              └─────────────┘
```

## Tech Stack

### Core Technologies

- **Language**: Go 1.21+
- **HTTP Framework**: Gin
- **Database**: PostgreSQL 15
- **Message Broker**: NATS
- **Authentication**: JWT
- **Password Hashing**: bcrypt

### DevOps & Deployment

- **Containerization**: Docker & Docker Compose
- **Orchestration**: Docker Compose (local), Kubernetes ready
- **Health Checks**: Built-in health endpoints

### Development Tools

- **Testing**: Go testing package + testify
- **Configuration**: Environment variables with godotenv
- **Logging**: Structured logging with logrus
- **Documentation**: Comprehensive Markdown docs

## Setup & Installation

### Prerequisites

- Docker and Docker Compose installed
- Go 1.21+ (for local development)
- Git

### Quick Start with Docker

1. **Clone the repository**

   ```bash
   git clone https://github.com/oyen-bright/goshop.git
   cd goshop
   ```

2. **Set up environment variables**

   ```bash
   cp .env.example .env
   # Edit .env with your preferred settings
   ```

3. **Start all services**

   ```bash
   docker-compose up -d
   ```

4. **Verify services are running**

   ```bash
   # Check all containers
   docker-compose ps

   # Check service health
   curl http://localhost:8000/health  # API Gateway
   curl http://localhost:8080/health  # User Service
   curl http://localhost:8081/health  # Product Service
   curl http://localhost:8082/health  # Order Service
   curl http://localhost:8083/health  # Notification Service
   ```

### Local Development Setup

1. **Install dependencies**

   ```bash
   go mod download
   ```

2. **Start infrastructure services**

   ```bash
   # Start only databases and NATS
   docker-compose up -d postgres-users postgres-products postgres-orders nats
   ```

3. **Run services individually**

   ```bash
   # Terminal 1 - User Service
   cd services/user-service && go run main.go

   # Terminal 2 - Product Service
   cd services/product-service && PORT=8081 go run main.go

   # Terminal 3 - Order Service
   cd services/order-service && PORT=8082 go run main.go

   # Terminal 4 - Notification Service
   cd services/notification-service && PORT=8083 go run main.go

   # Terminal 5 - API Gateway
   cd services/api-gateway && PORT=8000 go run main.go
   ```

## Configuration

### Environment Variables

The application uses environment variables for configuration. Copy `.env.example` to `.env` and customize:

```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASS=password
DB_NAME=goshop

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production

# Service URLs
USER_SERVICE_URL=http://localhost:8080
PRODUCT_SERVICE_URL=http://localhost:8081
ORDER_SERVICE_URL=http://localhost:8082

# Message Broker
NATS_URL=nats://localhost:4222
```

### Service Ports

- **API Gateway**: 8000
- **User Service**: 8080
- **Product Service**: 8081
- **Order Service**: 8082
- **Notification Service**: 8083
- **NATS**: 4222
- **PostgreSQL Instances**: 5432, 5433, 5434

## 📊 API Documentation

### Authentication Endpoints

#### Register User

```bash
curl -X POST http://localhost:8000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "johndoe",
    "email": "john@example.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe",
    "phone": "+1234567890",
    "address": "123 Main St, City, Country"
  }'
```

#### Login

```bash
curl -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Product Endpoints

#### Get All Products

```bash
curl "http://localhost:8000/api/v1/products?page=1&page_size=10&category=electronics"
```

#### Get Product by ID

```bash
curl http://localhost:8000/api/v1/products/1
```

#### Create Product (Protected)

```bash
curl -X POST http://localhost:8000/api/v1/products \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "name": "iPhone 15",
    "description": "Latest iPhone model",
    "price": 999.99,
    "stock": 50,
    "category": "electronics",
    "sku": "IPH15-001",
    "image_url": "https://example.com/iphone15.jpg"
  }'
```

#### Search Products

```bash
curl "http://localhost:8000/api/v1/products/search?search=iphone&category=electronics"
```

### Order Endpoints

#### Create Order (Protected)

```bash
curl -X POST http://localhost:8000/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "product_id": 1,
    "quantity": 2,
    "shipping_address": "123 Main St, City, Country",
    "payment_method": "credit_card"
  }'
```

#### Get User Orders (Protected)

```bash
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  "http://localhost:8000/api/v1/orders?page=1&page_size=10"
```

#### Get Order by ID (Protected)

```bash
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  http://localhost:8000/api/v1/orders/1
```

### User Profile Endpoints

#### Get Profile (Protected)

```bash
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  http://localhost:8000/api/v1/users/profile
```

#### Update Profile (Protected)

```bash
curl -X PUT http://localhost:8000/api/v1/users/profile \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "first_name": "John",
    "last_name": "Smith",
    "phone": "+1234567890",
    "address": "456 New St, City, Country"
  }'
```

## Testing

### Run Unit Tests

```bash
# Test all services
go test ./...

# Test specific service
go test ./services/user-service/...

# Test with coverage
go test -cover ./...

# Test with verbose output
go test -v ./...
```

### Run Integration Tests

```bash
# Make sure services are running first
docker-compose up -d

# Run integration tests
go test ./tests/...
```

### Manual API Testing

```bash
# Install httpie for easier API testing (optional)
pip install httpie

# Test user registration
http POST localhost:8000/api/v1/auth/register \
  username=testuser \
  email=test@example.com \
  password=password123 \
  first_name=Test \
  last_name=User

# Test login and save token
http POST localhost:8000/api/v1/auth/login \
  email=test@example.com \
  password=password123

# Use token for protected endpoints
http GET localhost:8000/api/v1/users/profile \
  Authorization:"Bearer YOUR_TOKEN_HERE"
```

## 📈 Monitoring & Health Checks

### Service Health Endpoints

```bash
# Check individual service health
curl http://localhost:8080/health  # User Service
curl http://localhost:8081/health  # Product Service
curl http://localhost:8082/health  # Order Service
curl http://localhost:8083/health  # Notification Service
curl http://localhost:8000/health  # API Gateway
```

### NATS Monitoring

```bash
# NATS monitoring interface
curl http://localhost:8222/healthz
curl http://localhost:8222/varz
```

### Docker Health Checks

```bash
# Check container health
docker-compose ps

# View container logs
docker-compose logs user-service
docker-compose logs product-service
docker-compose logs order-service
docker-compose logs notification-service
docker-compose logs api-gateway
```

## Deployment

### Production Deployment with Docker

1. **Update environment variables for production**

   ```bash
   # Update .env with production values
   JWT_SECRET=your-production-secret-key
   DB_PASS=strong-production-password
   ENV=production
   ```

2. **Build and deploy**

   ```bash
   docker-compose -f docker-compose.yml up -d
   ```

3. **Set up reverse proxy (recommended)**
   ```nginx
   # nginx.conf example
   server {
       listen 80;
       server_name your-domain.com;

       location / {
           proxy_pass http://localhost:8000;
           proxy_set_header Host $host;
           proxy_set_header X-Real-IP $remote_addr;
       }
   }
   ```

### Kubernetes Deployment (Future)

The application is designed to be Kubernetes-ready with:

- Health checks configured
- Environment-based configuration
- Stateless service design
- Container-optimized builds

## Contributing

### Development Workflow

1. **Fork the repository**
2. **Create a feature branch**

   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **Make your changes**

   - Follow Go best practices
   - Write tests for new functionality
   - Update documentation as needed

4. **Test your changes**

   ```bash
   # Run tests
   go test ./...

   # Test with Docker
   docker-compose up -d
   # Run your manual tests
   ```

5. **Submit a pull request**

### Code Style Guidelines

- Follow Go conventions and `gofmt` formatting
- Use meaningful variable and function names
- Write comprehensive tests
- Document public functions and structures
- Handle errors appropriately
- Use structured logging

### Adding New Features

1. **New Service**: Follow the existing service structure in `services/`
2. **New Endpoint**: Add to appropriate service and update API Gateway routing
3. **New Event**: Define in `pkg/events/` and add consumers as needed
4. **Database Changes**: Add migrations to the `models` package

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Go community for excellent libraries and tools
- Docker for containerization platform
- NATS for lightweight messaging
- PostgreSQL for reliable database system
- Gin framework for HTTP routing

## 📞 Support

- **Documentation**: Check `docs/` directory for detailed architecture docs
- **Issues**: Open an issue on GitHub for bug reports or feature requests
- **Discussions**: Use GitHub Discussions for questions and community support

---

_Happy coding! 🚀_
