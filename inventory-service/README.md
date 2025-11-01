# Inventory Service

A microservice for managing product inventory in the QCommerce e-commerce platform. This service handles inventory tracking, stock management, low stock alerts, and stock availability checks.

## Architecture

```
inventory-service/
├── cmd/
│   └── server/           # Application entry point
├── configs/              # Configuration management
├── internal/
│   ├── cache/           # Redis caching layer
│   ├── clients/         # External service clients
│   ├── database/        # Data persistence layer
│   ├── handlers/        # HTTP request handlers
│   ├── logger/          # Logging utilities
│   ├── middleware/      # HTTP middleware
│   ├── models/          # Data models and DTOs
│   └── utils/           # Utility functions
├── migrations/          # Database migrations
└── docs/               # Documentation
```

## Features

- **Inventory Management**: Create, read, update, and delete inventory records
- **Stock Tracking**: Real-time inventory quantity management
- **Low Stock**: threshold-based Search
- **Stock Availability Checks**: Multi-product availability validation
- **Prepared Statements**: SQL injection protection
- **Redis Caching**: Performance optimization
- **Request Timeouts**: Configurable request timeout handling
- **Pagination & Filtering**: Efficient data retrieval
- **Health Checks**: Service monitoring endpoints

## API Endpoints

### Health Check

```
GET /api/v1/health
```

**Response:**

```json
{
  "service": "inventory-service",
  "version": "1.0.0",
  "status": "healthy",
  "database": "healthy",
  "redis": "healthy"
}
```

### Inventory Management

#### Create Inventory

```url
POST /api/v1/inventory
```

**Request Body:**

```json
{
  "product_id": "123e4567-e89b-12d3-a456-426614174000",
  "quantity": 100,
  "warehouse_location": "Warehouse A"
}
```

#### Get Inventory by ID

```
GET /api/v1/inventory/{id}
```

#### List Inventories with Filtering

```
GET /api/v1/inventory?limit=20&offset=0&sort_by=quantity+desc&min_quantity=10&max_quantity=100&warehouse=Warehouse A&product_id=123e4567-e89b-12d3-a456-426614174000
```

#### Update Inventory

```
PUT /api/v1/inventory/{id}
```

**Request Body:**

```json
{
  "quantity": 150,
  "warehouse_location": "Warehouse B"
}
```

#### Delete Inventory

```
DELETE /api/v1/inventory/{id}
```

### Stock Management

#### Get Low Stock Items

```
GET /api/v1/inventory/low-stock?threshold=10&limit=20&offset=0
```

#### Check Stock Availability

```
POST /api/v1/inventory/check-availability
```

**Request Body:**

```json
{
  "items": [
    {
      "product_id": "123e4567-e89b-12d3-a456-426614174000",
      "required_quantity": 5
    },
    {
      "product_id": "456e7890-e89b-12d3-a456-426614174001",
      "required_quantity": 3
    }
  ]
}
```

**Response:**

```json
{
  "available": true,
  "items": [
    {
      "product_id": "123e4567-e89b-12d3-a456-426614174000",
      "requested_quantity": 5,
      "available_stock": 100,
      "status": "available"
    },
    {
      "product_id": "456e7890-e89b-12d3-a456-426614174001",
      "requested_quantity": 3,
      "available_stock": 2,
      "status": "insufficient_stock"
    }
  ]
}
```

## Request Timeout Configuration

The service implements multiple layers of timeout protection:

### 1. Server-Level Timeouts

```go
httpServer := &http.Server{
    Addr:         ":8080",
    Handler:      router,
    ReadTimeout:  10 * time.Second,  // Time to read request
    WriteTimeout: 10 * time.Second,  // Time to write response
    IdleTimeout:  60 * time.Second,  // Keep-alive timeout
}
```

### 2. Middleware Timeout (5 seconds)

Applied globally to all routes:

```go
r.Use(middleware.TimeoutMiddleware(5 * time.Second))
```

### 3. Context-based Timeouts

Individual handlers can implement custom timeouts:

```go
ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
defer cancel()
```

## Configuration

### Environment Variables

```bash
# Server Configuration
SERVER_HOST=0.0.0.0
SERVER_PORT=8081
API_PREFIX=/api/v1

# Database Configuration
DB_HOST=postgres-inventory
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=inventory_db
DB_SSL_MODE=disable

# Redis Configuration
REDIS_HOST=redis
REDIS_PORT=6379
REDIS_PASSWORD=""
REDIS_DB=0

# Cache Configuration
CACHE_TTL=300s
CACHE_DEFAULT_TTL=300s

# External Services
PRODUCTS_SERVICE_URL=http://products-service:8080
SERVICE_TIMEOUT=10s

# Logging Configuration
LOG_LEVEL=info
LOG_FORMAT=json

# Security
REQUEST_TIMEOUT=5s
READ_TIMEOUT=10s
WRITE_TIMEOUT=10s
IDLE_TIMEOUT=60s
```

## Database Schema

```sql
CREATE TABLE inventories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL UNIQUE,
    quantity INT NOT NULL DEFAULT 0,
    warehouse_location TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_inventories_product_id ON inventories(product_id);
CREATE INDEX idx_inventories_warehouse_location ON inventories(warehouse_location);
```

## Testing

### API Testing Examples

#### Test Create Inventory

```bash
curl -X POST http://localhost:8081/api/v1/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "550e8400-e29b-41d4-a716-446655440000",
    "quantity": 50,
    "warehouse_location": "Main Warehouse - Aisle A3"
  }'
```

#### Test Stock Availability

```bash
curl -X POST http://localhost:8081/api/v1/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {
        "product_id": "550e8400-e29b-41d4-a716-446655440000",
        "required_quantity": 10
      }
    ]
  }'
```

## Docker Deployment

### Development Setup

```bash
# Start all services
docker-compose up

# Start only dependencies
docker-compose up postgres-inventory redis -d

# Run database migrations
docker-compose up inventory-service-migrate

# Check service logs
docker-compose logs -f inventory-service

# Stop all services
docker-compose down
```

### Local Development

```bash
# Start dependencies only
docker-compose up postgres-inventory redis -d

# Run with hot reload
air

# Or run directly
go run cmd/server/main.go
```

## Performance Optimizations

- **Redis Caching**: Inventory data caching with TTL
- **Database Indexing**: Optimized queries with proper indexes
- **Connection Pooling**: Efficient database connection management
- **Prepared Statements**: Query compilation optimization
- **Pagination**: Memory-efficient data retrieval

## Error Handling

Standard error response format:

```json
{
  "error": {
    "code": "resource_not_found",
    "error": "Inventory not found"
  },
  "service": "inventory-service",
  "version": "1.0.0"
}
```

Common error codes:

- `resource_not_found` (404)
- `invalid_input` (400)
- `validation_error` (400)
- `request_timeout` (408)
- `internal_server_error` (500)
- `service_unavailable` (503)

## Dependencies

- **Gorilla Mux**: HTTP routing
- **PostgreSQL**: Primary database
- **Redis**: Caching layer
- **Zap**: Structured logging
- **Validator**: Input validation
- **UUID**: Unique identifier generation
- **Testify**: Testing framework