# GoShop Microservices Architecture

## Overview

GoShop is a microservices-based e-commerce backend built with Go, demonstrating modern distributed system patterns including service communication, event-driven architecture, and containerization.

## Architecture Diagram

```
┌─────────────────┐
│   API Gateway   │
│   (Port 8000)   │
└─────────┬───────┘
          │
    ┌─────┼─────┐
    │     │     │
    ▼     ▼     ▼
┌─────┐ ┌─────┐ ┌─────┐
│User │ │Prod │ │Order│
│8080 │ │8081 │ │8082 │
└──┬──┘ └──┬──┘ └──┬──┘
   │       │       │
   ▼       ▼       ▼
┌─────┐ ┌─────┐ ┌─────┐
│PG   │ │PG   │ │PG   │
│Users│ │Prod │ │Order│
└─────┘ └─────┘ └─────┘
   │       │       │
   └───────┼───────┘
           │
       ┌───▼───┐
       │ NATS  │
       │ 4222  │
       └───┬───┘
           │
           ▼
      ┌─────────┐
      │ Notify  │
      │  8083   │
      └─────────┘
```

## Service Responsibilities

### 1. API Gateway (Port 8000)

- **Purpose**: Single entry point for all client requests
- **Responsibilities**:
  - Request routing to appropriate microservices
  - JWT token validation
  - CORS handling
  - Load balancing (future)
  - Rate limiting (future)
- **Technology**: Gin HTTP framework
- **Dependencies**: All microservices

### 2. User Service (Port 8080)

- **Purpose**: User management and authentication
- **Responsibilities**:
  - User registration and login
  - JWT token generation
  - Profile management
  - Password hashing with bcrypt
- **Database**: PostgreSQL (goshop_users)
- **Technology**: Gin, JWT, bcrypt
- **Dependencies**: PostgreSQL, NATS

### 3. Product Service (Port 8081)

- **Purpose**: Product catalog management
- **Responsibilities**:
  - CRUD operations for products
  - Stock management
  - Product search and filtering
  - Inventory tracking
- **Database**: PostgreSQL (goshop_products)
- **Technology**: Gin
- **Dependencies**: PostgreSQL

### 4. Order Service (Port 8082)

- **Purpose**: Order processing and management
- **Responsibilities**:
  - Order creation and validation
  - Stock verification via Product Service
  - User information retrieval via User Service
  - Order status management
  - Event publishing for order events
- **Database**: PostgreSQL (goshop_orders)
- **Technology**: Gin, HTTP client for service calls
- **Dependencies**: PostgreSQL, NATS, User Service, Product Service

### 5. Notification Service (Port 8083)

- **Purpose**: Event-driven notification handling
- **Responsibilities**:
  - Listen to order events via NATS
  - Send email notifications (simulated)
  - Send SMS notifications (simulated)
  - Push notifications (simulated)
- **Technology**: NATS subscriber
- **Dependencies**: NATS

## Data Flow

### 1. User Registration Flow

```
Client → API Gateway → User Service → PostgreSQL
                          ↓
                    JWT Token Generated
                          ↓
                    Response to Client
```

### 2. Product Creation Flow

```
Client → API Gateway → Product Service → PostgreSQL
```

### 3. Order Creation Flow

```
Client → API Gateway → Order Service
                          ↓
                    Check Product Stock
                          ↓
                    Product Service → PostgreSQL
                          ↓
                    Get User Info
                          ↓
                    User Service → PostgreSQL
                          ↓
                    Create Order → PostgreSQL
                          ↓
                    Reduce Stock → Product Service
                          ↓
                    Publish Event → NATS
                          ↓
                    Notification Service → Send Notifications
```

## Event-Driven Architecture

### Events Published

- **order.created**: Published when a new order is successfully created
  - Contains: OrderID, UserID, ProductID, Quantity, Total, Email

### Event Consumers

- **Notification Service**: Listens to `order.created` events and sends notifications

### Message Broker

- **NATS**: Lightweight, high-performance messaging system
- **Subjects**:
  - `order.created`
  - Future: `order.cancelled`, `product.stock.low`, `user.registered`

## Database Design

### User Service Database (goshop_users)

```sql
users:
- id (PRIMARY KEY)
- username (UNIQUE)
- email (UNIQUE)
- password (hashed)
- first_name
- last_name
- phone
- address
- created_at
- updated_at
```

### Product Service Database (goshop_products)

```sql
products:
- id (PRIMARY KEY)
- name
- description
- price
- stock
- category
- image_url
- sku (UNIQUE)
- is_active
- created_at
- updated_at
```

### Order Service Database (goshop_orders)

```sql
orders:
- id (PRIMARY KEY)
- user_id
- product_id
- quantity
- unit_price
- total_price
- status
- order_date
- shipping_address
- payment_method
- created_at
- updated_at
```

## Security

### Authentication & Authorization

- **JWT Tokens**: Used for stateless authentication
- **Token Validation**: Performed at API Gateway level
- **Password Security**: bcrypt hashing with salt
- **CORS**: Configured for cross-origin requests

### Inter-Service Communication

- **Internal Endpoints**: Separate routes for service-to-service communication
- **Network Security**: Services communicate within Docker network
- **Future**: Service mesh for encrypted communication

## Scalability Considerations

### Horizontal Scaling

- Each service can be scaled independently
- Database per service pattern (microservice isolation)
- Stateless services enable easy scaling

### Performance Optimizations

- Connection pooling for databases
- Async event processing via NATS
- Caching layer (Redis) can be added
- Read replicas for databases

### Monitoring & Observability

- Health check endpoints for all services
- Structured logging with levels
- Metrics collection (Prometheus) - future
- Distributed tracing (Jaeger) - future

## Deployment

### Docker Containerization

- Each service has its own Dockerfile
- Multi-stage builds for optimized images
- Health checks in docker-compose

### Container Orchestration

- docker-compose for local development
- Kubernetes manifests for production (future)
- Helm charts for easier K8s deployment (future)

## Development Patterns

### Code Organization

- Clean Architecture principles
- Separation of concerns (handlers, services, repositories)
- Dependency injection
- Interface-based design

### Error Handling

- Structured error responses
- Proper HTTP status codes
- Error logging and monitoring

### Testing Strategy

- Unit tests for business logic
- Integration tests for API endpoints
- End-to-end tests for complete flows
- Mock repositories for isolated testing

## Future Enhancements

### Technical Improvements

1. **Service Discovery**: Consul or etcd
2. **Circuit Breakers**: Hystrix pattern for resilience
3. **Caching**: Redis for session and data caching
4. **Monitoring**: Prometheus, Grafana, Jaeger
5. **Security**: OAuth2, service mesh (Istio)

### Business Features

1. **Payment Service**: Integration with payment gateways
2. **Inventory Service**: Advanced inventory management
3. **Recommendation Service**: ML-based product recommendations
4. **Analytics Service**: Business intelligence and reporting
5. **Admin Dashboard**: Web-based admin interface

## Technology Stack Summary

- **Language**: Go 1.21+
- **HTTP Framework**: Gin
- **Database**: PostgreSQL 15
- **Message Broker**: NATS
- **Authentication**: JWT
- **Containerization**: Docker & Docker Compose
- **Testing**: Go testing package + testify
- **Documentation**: Markdown

This architecture provides a solid foundation for a scalable, maintainable e-commerce platform while demonstrating modern microservices patterns and best practices.
