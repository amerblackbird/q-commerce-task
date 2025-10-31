# Inventory Service

A microservice for managing product inventory in the QCommerce e-commerce platform. This service handles inventory tracking, stock management, low stock alerts, and stock availability checks.

## 🏗️ Architecture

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

## 🚀 Features

- **Inventory Management**: Create, read, update, and delete inventory records
- **Stock Tracking**: Real-time inventory quantity management
- **Low Stock Alerts**: Configurable threshold-based alerts
- **Stock Availability Checks**: Multi-product availability validation
- **Warehouse Location Tracking**: Multi-warehouse inventory support
- **Prepared Statements**: SQL injection protection
- **Redis Caching**: Performance optimization
- **Request Timeouts**: Configurable request timeout handling
- **Pagination & Filtering**: Efficient data retrieval
- **Health Checks**: Service monitoring endpoints

## 📋 API Endpoints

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

## 🛠️ Request Timeout Configuration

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

## 🔧 Configuration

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

### Configuration File Example

```yaml
# config.yaml
server:
  host: "0.0.0.0"
  port: 8081
  api_prefix: "/api/v1"
  timeout:
    read: "10s"
    write: "10s"
    idle: "60s"
    request: "5s"

database:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "postgres"
  name: "inventory_db"
  ssl_mode: "disable"
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime: "5m"

redis:
  host: "localhost"
  port: 6379
  password: ""
  db: 0
  pool_size: 10
  dial_timeout: "5s"
  read_timeout: "3s"
  write_timeout: "3s"

cache:
  ttl: "300s"
  default_ttl: "300s"

services:
  products_service_url: "http://localhost:8080"
  timeout: "10s"

logging:
  level: "info"
  format: "json"
```

## 🗄️ Database Schema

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

## 🧪 Testing

### API Testing Examples

#### Test Create Inventory

```bash
# Create inventory for a laptop product
curl -X POST http://localhost:8081/api/v1/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "550e8400-e29b-41d4-a716-446655440000",
    "quantity": 50,
    "warehouse_location": "Main Warehouse - Aisle A3"
  }'

# Expected Response (201 Created):
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "product_id": "550e8400-e29b-41d4-a716-446655440000",
  "quantity": 50,
  "warehouse_location": "Main Warehouse - Aisle A3",
  "created_at": "2025-11-01T10:30:00Z",
  "updated_at": "2025-11-01T10:30:00Z"
}
```

#### Test Get Inventory by ID

```bash
# Get specific inventory record
curl -X GET http://localhost:8081/api/v1/inventory/123e4567-e89b-12d3-a456-426614174000

# Expected Response (200 OK):
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "product_id": "550e8400-e29b-41d4-a716-446655440000",
  "quantity": 50,
  "warehouse_location": "Main Warehouse - Aisle A3",
  "created_at": "2025-11-01T10:30:00Z",
  "updated_at": "2025-11-01T10:30:00Z"
}
```

#### Test List Inventories with Advanced Filtering

```bash
# List all inventories with pagination
curl "http://localhost:8081/api/v1/inventory?limit=10&offset=0"

# Filter by warehouse and quantity range
curl "http://localhost:8081/api/v1/inventory?warehouse=Main%20Warehouse&min_quantity=10&max_quantity=100&limit=20&offset=0"

# Sort by quantity descending with product filter
curl "http://localhost:8081/api/v1/inventory?sort_by=quantity+desc&product_id=550e8400-e29b-41d4-a716-446655440000"

# Search with query parameter
curl "http://localhost:8081/api/v1/inventory?query=Warehouse&limit=5"

# Expected Response (200 OK):
{
  "data": [
    {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "product_id": "550e8400-e29b-41d4-a716-446655440000",
      "quantity": 50,
      "warehouse_location": "Main Warehouse - Aisle A3",
      "created_at": "2025-11-01T10:30:00Z",
      "updated_at": "2025-11-01T10:30:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 10,
  "total_pages": 1
}
```

#### Test Update Inventory

```bash
# Update quantity only
curl -X PUT http://localhost:8081/api/v1/inventory/123e4567-e89b-12d3-a456-426614174000 \
  -H "Content-Type: application/json" \
  -d '{
    "quantity": 75
  }'

# Update warehouse location only
curl -X PUT http://localhost:8081/api/v1/inventory/123e4567-e89b-12d3-a456-426614174000 \
  -H "Content-Type: application/json" \
  -d '{
    "warehouse_location": "Secondary Warehouse - Zone B1"
  }'

# Update both quantity and location
curl -X PUT http://localhost:8081/api/v1/inventory/123e4567-e89b-12d3-a456-426614174000 \
  -H "Content-Type: application/json" \
  -d '{
    "quantity": 100,
    "warehouse_location": "Distribution Center - Rack 15"
  }'

# Expected Response (200 OK):
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "product_id": "550e8400-e29b-41d4-a716-446655440000",
  "quantity": 100,
  "warehouse_location": "Distribution Center - Rack 15",
  "created_at": "2025-11-01T10:30:00Z",
  "updated_at": "2025-11-01T11:45:00Z"
}
```

#### Test Delete Inventory

```bash
# Delete inventory record
curl -X DELETE http://localhost:8081/api/v1/inventory/123e4567-e89b-12d3-a456-426614174000

# Expected Response (204 No Content)
```

#### Test Get Low Stock Items

```bash
# Get items with default threshold (10)
curl "http://localhost:8081/api/v1/inventory/low-stock"

# Get items with custom threshold
curl "http://localhost:8081/api/v1/inventory/low-stock?threshold=25&limit=10&offset=0"

# Get low stock items from specific warehouse
curl "http://localhost:8081/api/v1/inventory/low-stock?threshold=15&warehouse=Main%20Warehouse"

# Expected Response (200 OK):
{
  "data": [
    {
      "id": "456e7890-e89b-12d3-a456-426614174001",
      "product_id": "660e8400-e29b-41d4-a716-446655440001",
      "quantity": 5,
      "warehouse_location": "Main Warehouse - Aisle C2",
      "created_at": "2025-11-01T09:15:00Z",
      "updated_at": "2025-11-01T09:15:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 10,
  "total_pages": 1
}
```

#### Test Stock Availability (Single Product)

```bash
# Check availability for one product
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

# Expected Response (200 OK):
{
  "available": true,
  "items": [
    {
      "product_id": "550e8400-e29b-41d4-a716-446655440000",
      "requested_quantity": 10,
      "available_stock": 50,
      "status": "available"
    }
  ]
}
```

#### Test Stock Availability (Multiple Products)

```bash
# Check availability for multiple products (shopping cart scenario)
curl -X POST http://localhost:8081/api/v1/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {
        "product_id": "550e8400-e29b-41d4-a716-446655440000",
        "required_quantity": 2
      },
      {
        "product_id": "660e8400-e29b-41d4-a716-446655440001",
        "required_quantity": 1
      },
      {
        "product_id": "770e8400-e29b-41d4-a716-446655440002",
        "required_quantity": 5
      }
    ]
  }'

# Expected Response (200 OK) - Mixed availability:
{
  "available": false,
  "items": [
    {
      "product_id": "550e8400-e29b-41d4-a716-446655440000",
      "requested_quantity": 2,
      "available_stock": 50,
      "status": "available"
    },
    {
      "product_id": "660e8400-e29b-41d4-a716-446655440001",
      "requested_quantity": 1,
      "available_stock": 5,
      "status": "available"
    },
    {
      "product_id": "770e8400-e29b-41d4-a716-446655440002",
      "requested_quantity": 5,
      "available_stock": 0,
      "status": "out_of_stock"
    }
  ]
}
```

#### Test Timeout Handling

```bash
# Test with curl timeout (should complete normally)
curl -X GET "http://localhost:8081/api/v1/inventory/123e4567-e89b-12d3-a456-426614174000" \
  --max-time 3

# Test with very short timeout to trigger timeout error
curl -X GET "http://localhost:8081/api/v1/inventory" \
  --max-time 1

# Expected Timeout Response (408 Request Timeout):
{
  "error": {
    "code": "request_timeout",
    "message": "Request timeout exceeded"
  }
}
```

#### Test Error Scenarios

```bash
# Test invalid UUID format
curl -X GET "http://localhost:8081/api/v1/inventory/invalid-uuid"

# Expected Response (400 Bad Request):
{
  "error": {
    "code": "invalid_input",
    "message": "Invalid Inventory ID format"
  },
  "service": "inventory-service",
  "version": "1.0.0"
}

# Test non-existent inventory
curl -X GET "http://localhost:8081/api/v1/inventory/999e9999-e99b-99d9-a999-999999999999"

# Expected Response (404 Not Found):
{
  "error": {
    "code": "resource_not_found",
    "message": "Inventory not found"
  },
  "service": "inventory-service",
  "version": "1.0.0"
}

# Test validation error
curl -X POST http://localhost:8081/api/v1/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "invalid-uuid",
    "quantity": -5
  }'

# Expected Response (400 Bad Request):
{
  "error": {
    "code": "validation_error",
    "message": "Validation failed",
    "details": {
      "product_id": [
        {
          "code": "uuid",
          "message": "This field must be a valid UUID"
        }
      ],
      "quantity": [
        {
          "code": "gte",
          "message": "This field must be greater than or equal to 0"
        }
      ]
    }
  },
  "service": "inventory-service",
  "version": "1.0.0"
}
```

#### Test Health Check

```bash
# Check service health
curl http://localhost:8081/api/v1/health

# Expected Response (200 OK):
{
  "service": "inventory-service",
  "version": "1.0.0",
  "status": "healthy",
  "database": "healthy",
  "redis": "healthy"
}

# Unhealthy response example (503 Service Unavailable):
{
  "service": "inventory-service",
  "version": "1.0.0",
  "status": "unhealthy",
  "database": "unhealthy",
  "redis": "healthy"
}
```

### Unit Testing

```bash
go test ./internal/...
```

### Integration Testing

```bash
# Start dependencies
docker-compose up postgres-inventory redis -d

# Run integration tests
go test -tags=integration ./...
```

## 🐳 Docker Deployment

### Development Setup

```bash
# 1. Start all services with docker-compose
docker-compose up

# 2. Start only dependencies (for local development)
docker-compose up postgres-inventory redis -d

# 3. Run database migrations
docker-compose up inventory-service-migrate

# 4. Check service logs
docker-compose logs -f inventory-service

# 5. Stop all services
docker-compose down

# 6. Clean up (remove volumes)
docker-compose down -v
```

### Local Development with Hot Reload

```bash
# 1. Start dependencies only
docker-compose up postgres-inventory redis -d

# 2. Install air for hot reload (if not installed)
go install github.com/cosmtrek/air@latest

# 3. Run with hot reload
air

# Or run directly
go run cmd/server/main.go
```

### Production Deployment

```bash
# 1. Build production image
docker build -t inventory-service:latest .

# 2. Tag for registry
docker tag inventory-service:latest your-registry.com/inventory-service:v1.0.0

# 3. Push to registry
docker push your-registry.com/inventory-service:v1.0.0

# 4. Deploy with production compose
docker-compose -f docker-compose.prod.yml up -d

# 5. Health check after deployment
curl http://localhost:8081/api/v1/health
```

### Docker Compose Override Examples

Create `docker-compose.override.yml` for development:

```yaml
version: '3.8'

services:
  inventory-service:
    volumes:
      - .:/app
      - /app/vendor
    environment:
      - LOG_LEVEL=debug
      - DB_HOST=localhost
      - REDIS_HOST=localhost
    ports:
      - "8081:8080"
    command: air

  postgres-inventory:
    ports:
      - "5433:5432"
    volumes:
      - ./testdata:/docker-entrypoint-initdb.d
    environment:
      - POSTGRES_DB=inventory_db_dev

  redis:
    ports:
      - "6379:6379"
    command: redis-server --appendonly yes
```

### Multi-Stage Docker Build Example

```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/server/main.go

# Production stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

COPY --from=builder /app/main .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./main"]
```

### Container Health Checks

```yaml
services:
  inventory-service:
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/api/v1/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s
```

### Kubernetes Deployment Example

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: inventory-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: inventory-service
  template:
    metadata:
      labels:
        app: inventory-service
    spec:
      containers:
      - name: inventory-service
        image: inventory-service:v1.0.0
        ports:
        - containerPort: 8080
        env:
        - name: DB_HOST
          value: "postgres-inventory"
        - name: REDIS_HOST
          value: "redis"
        livenessProbe:
          httpGet:
            path: /api/v1/health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /api/v1/health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
```

## 📊 Monitoring & Logging

### Health Check Endpoint

```bash
# Basic health check
curl http://localhost:8081/api/v1/health

# Health check with jq formatting
curl http://localhost:8081/api/v1/health | jq .

# Automated health monitoring script
#!/bin/bash
while true; do
  response=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8081/api/v1/health)
  if [ $response -eq 200 ]; then
    echo "$(date): Service is healthy"
  else
    echo "$(date): Service is unhealthy (HTTP $response)"
  fi
  sleep 30
done
```

### Structured Logging Examples

```json
// Successful request log
{
  "level": "info",
  "ts": "2025-11-01T10:30:00.123Z",
  "msg": "HTTP request completed",
  "method": "GET",
  "path": "/api/v1/inventory/123e4567-e89b-12d3-a456-426614174000",
  "status_code": 200,
  "duration_ms": 45.67,
  "request_id": "req-456e7890-e89b-12d3-a456-426614174001",
  "user_agent": "curl/7.68.0",
  "remote_addr": "192.168.1.100"
}

// Error log example
{
  "level": "error",
  "ts": "2025-11-01T10:31:00.456Z",
  "msg": "Database query failed",
  "error": "connection timeout",
  "query": "SELECT * FROM inventories WHERE id = $1",
  "duration_ms": 5000,
  "request_id": "req-789e0123-e89b-12d3-a456-426614174002",
  "inventory_id": "123e4567-e89b-12d3-a456-426614174000"
}

// Cache operation log
{
  "level": "debug",
  "ts": "2025-11-01T10:32:00.789Z",
  "msg": "Cache operation",
  "operation": "get",
  "key": "inventory:123e4567-e89b-12d3-a456-426614174000",
  "hit": true,
  "duration_ms": 2.34,
  "ttl_seconds": 245
}
```

### Performance Metrics

```bash
# Custom metrics endpoint (if implemented)
curl http://localhost:8081/metrics

# Example metrics output:
# inventory_requests_total{method="GET",status="200"} 1547
# inventory_requests_duration_seconds{method="GET",quantile="0.5"} 0.045
# inventory_requests_duration_seconds{method="GET",quantile="0.95"} 0.125
# inventory_cache_hits_total 892
# inventory_cache_misses_total 156
# inventory_database_connections_active 5
# inventory_database_connections_idle 15
```

### Log Analysis Examples

```bash
# Filter logs by level
docker-compose logs inventory-service | jq 'select(.level == "error")'

# Monitor request latency
docker-compose logs inventory-service | jq 'select(.duration_ms > 100)'

# Track cache performance
docker-compose logs inventory-service | grep "Cache operation" | jq '.hit'

# Monitor database operations
docker-compose logs inventory-service | jq 'select(.msg == "Database query")'

# Real-time log monitoring
docker-compose logs -f inventory-service | jq -c 'select(.level == "error" or .duration_ms > 1000)'
```

### Alerting Examples

```yaml
# Prometheus alerting rules
groups:
  - name: inventory-service
    rules:
      - alert: InventoryServiceDown
        expr: up{job="inventory-service"} == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Inventory service is down"
          description: "Inventory service has been down for more than 1 minute"

      - alert: InventoryHighErrorRate
        expr: rate(inventory_requests_total{status=~"5.."}[5m]) > 0.1
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "High error rate in inventory service"
          description: "Error rate is {{ $value }} requests per second"

      - alert: InventoryHighLatency
        expr: histogram_quantile(0.95, rate(inventory_requests_duration_seconds_bucket[5m])) > 1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High latency in inventory service"
          description: "95th percentile latency is {{ $value }} seconds"

      - alert: InventoryDatabaseConnectionsHigh
        expr: inventory_database_connections_active > 20
        for: 3m
        labels:
          severity: warning
        annotations:
          summary: "High database connection usage"
          description: "Active connections: {{ $value }}"

      - alert: InventoryCacheMissRateHigh
        expr: rate(inventory_cache_misses_total[5m]) / rate(inventory_cache_hits_total[5m]) > 0.5
        for: 5m
        labels:
          severity: info
        annotations:
          summary: "High cache miss rate"
          description: "Cache miss rate is {{ $value }}"
```

### Monitoring Dashboard Queries

```sql
-- Grafana dashboard queries

-- Request rate per minute
rate(inventory_requests_total[1m])

-- Error rate percentage
(rate(inventory_requests_total{status=~"5.."}[5m]) / rate(inventory_requests_total[5m])) * 100

-- Response time 95th percentile
histogram_quantile(0.95, rate(inventory_requests_duration_seconds_bucket[5m]))

-- Database connection pool usage
inventory_database_connections_active / inventory_database_connections_max * 100

-- Cache hit rate
rate(inventory_cache_hits_total[5m]) / (rate(inventory_cache_hits_total[5m]) + rate(inventory_cache_misses_total[5m])) * 100

-- Low stock items count
inventory_low_stock_items_total

-- Memory usage
process_resident_memory_bytes / 1024 / 1024

-- Goroutines count
go_goroutines
```

### Log Aggregation with ELK Stack

```yaml
# docker-compose.monitoring.yml
version: '3.8'

services:
  elasticsearch:
    image: docker.elastic.co/elasticsearch/elasticsearch:8.8.0
    environment:
      - discovery.type=single-node
      - xpack.security.enabled=false
    ports:
      - "9200:9200"

  kibana:
    image: docker.elastic.co/kibana/kibana:8.8.0
    ports:
      - "5601:5601"
    environment:
      - ELASTICSEARCH_HOSTS=http://elasticsearch:9200

  filebeat:
    image: docker.elastic.co/beats/filebeat:8.8.0
    volumes:
      - ./filebeat.yml:/usr/share/filebeat/filebeat.yml
      - /var/lib/docker/containers:/var/lib/docker/containers:ro
      - /var/run/docker.sock:/var/run/docker.sock:ro
    depends_on:
      - elasticsearch
```

### Custom Metrics Implementation

```go
// metrics.go
package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    RequestsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "inventory_requests_total",
            Help: "Total number of requests",
        },
        []string{"method", "endpoint", "status"},
    )

    RequestDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "inventory_request_duration_seconds",
            Help: "Request duration in seconds",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "endpoint"},
    )

    CacheOperations = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "inventory_cache_operations_total",
            Help: "Total cache operations",
        },
        []string{"operation", "result"},
    )

    DatabaseConnections = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "inventory_database_connections",
            Help: "Current database connections",
        },
        []string{"state"},
    )

    LowStockItems = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "inventory_low_stock_items_total",
            Help: "Number of items with low stock",
        },
    )
)
```

## 🔒 Security Features

- **Prepared Statements**: Protection against SQL injection
- **Input Validation**: Request validation with custom validators
- **UUID Validation**: Proper UUID format validation
- **Error Handling**: Sanitized error responses
- **Request Timeouts**: Protection against long-running requests

## 🚀 Performance Optimizations

- **Redis Caching**: Inventory data caching with TTL
- **Database Indexing**: Optimized queries with proper indexes
- **Connection Pooling**: Efficient database connection management
- **Prepared Statements**: Query compilation optimization
- **Pagination**: Memory-efficient data retrieval

## 📈 Scalability

- **Stateless Design**: Horizontal scaling support
- **Database Separation**: Dedicated inventory database
- **Caching Layer**: Reduced database load
- **Connection Pooling**: Efficient resource utilization
- **Health Checks**: Load balancer integration

## 🐛 Error Handling

Standard error response format:

```json
{
  "error": {
    "code": "resource_not_found",
    "message": "Inventory not found"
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

## 🔄 Development Workflow

### 1. Initial Setup

```bash
# Clone the repository
git clone https://github.com/your-org/qcommerce-inventory-service.git
cd qcommerce-inventory-service

# Install Go dependencies
go mod tidy

# Install development tools
go install github.com/cosmtrek/air@latest
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Set up environment
cp .env.example .env
# Edit .env with your configuration
```

### 2. Database Setup

```bash
# Start PostgreSQL
docker-compose up postgres-inventory -d

# Run migrations
migrate -path migrations -database "postgres://postgres:postgres@localhost:5433/inventory_db?sslmode=disable" up

# Verify migration
migrate -path migrations -database "postgres://postgres:postgres@localhost:5433/inventory_db?sslmode=disable" version

# Create test data (optional)
psql -h localhost -p 5433 -U postgres -d inventory_db -c "
INSERT INTO inventories (product_id, quantity, warehouse_location) VALUES 
('550e8400-e29b-41d4-a716-446655440000', 100, 'Main Warehouse - A1'),
('660e8400-e29b-41d4-a716-446655440001', 50, 'Main Warehouse - B2'),
('770e8400-e29b-41d4-a716-446655440002', 25, 'Secondary Warehouse - C3');"
```

### 3. Testing Workflow

```bash
# Run unit tests
go test ./internal/... -v

# Run tests with coverage
go test ./internal/... -v -cover -coverprofile=coverage.out

# View coverage report
go tool cover -html=coverage.out

# Run integration tests (requires running services)
go test -tags=integration ./tests/... -v

# Run specific test
go test ./internal/handlers -run TestCreateInventory -v

# Benchmark tests
go test ./internal/... -bench=. -benchmem
```

### 4. Code Quality

```bash
# Run linter
golangci-lint run

# Format code
go fmt ./...

# Vet code
go vet ./...

# Check for security issues
gosec ./...

# Generate documentation
godoc -http=:6060
# Visit http://localhost:6060/pkg/qcommerce-inventory-service/
```

### 5. Development Server

```bash
# Hot reload development
air

# Debug mode
air -- -debug

# Run with specific config
air -- -config config/dev.yaml

# Manual run
go run cmd/server/main.go

# Build and run
go build -o bin/inventory-service cmd/server/main.go
./bin/inventory-service
```

### 6. API Development Testing

```bash
# Install httpie for better API testing
pip install httpie

# Test with httpie
http POST localhost:8081/api/v1/inventory \
  product_id=550e8400-e29b-41d4-a716-446655440000 \
  quantity:=100 \
  warehouse_location="Test Warehouse"

# Test with real data
http GET localhost:8081/api/v1/inventory \
  limit==10 \
  min_quantity==10 \
  sort_by==quantity+desc

# Load testing with hey
hey -n 1000 -c 10 http://localhost:8081/api/v1/health
```

### 7. Migration Management

```bash
# Create new migration
migrate create -ext sql -dir migrations -seq add_index_warehouse

# Apply all pending migrations
migrate -path migrations -database $DATABASE_URL up

# Rollback last migration
migrate -path migrations -database $DATABASE_URL down 1

# Reset database (careful!)
migrate -path migrations -database $DATABASE_URL drop
migrate -path migrations -database $DATABASE_URL up

# Check migration status
migrate -path migrations -database $DATABASE_URL version
```

### 8. Debugging

```bash
# Run with delve debugger
dlv debug cmd/server/main.go

# Debug with VS Code
# Add to .vscode/launch.json:
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug Inventory Service",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}/cmd/server/main.go",
      "env": {
        "DB_HOST": "localhost",
        "DB_PORT": "5433"
      }
    }
  ]
}
```

### 9. Git Workflow

```bash
# Feature development
git checkout -b feature/inventory-alerts
git add .
git commit -m "feat: add low stock alert functionality"
git push origin feature/inventory-alerts

# Code review and merge
# Create PR, review, merge to main

# Release preparation
git tag v1.0.0
git push origin v1.0.0

# Hotfix workflow
git checkout -b hotfix/critical-bug main
# Fix bug
git commit -m "fix: resolve critical inventory calculation bug"
git push origin hotfix/critical-bug
```

## 📚 Dependencies

- **Gorilla Mux**: HTTP routing
- **PostgreSQL**: Primary database
- **Redis**: Caching layer
- **Zap**: Structured logging
- **Validator**: Input validation
- **UUID**: Unique identifier generation
- **Testify**: Testing framework