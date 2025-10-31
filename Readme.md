# Q-Commerce Microservices Platform

A production-ready e-commerce microservices platform built with Go, featuring products catalog management and inventory tracking with real-time stock availability checking.

## 🚀 Quick Start

```bash
# Clone the repository
git clone <repository-url>
cd qcommerce

# Start all services with Docker Compose
docker-compose up -d

# Verify services are running
curl http://localhost:8080/api/health  # Products Service
curl http://localhost:8081/api/health  # Inventory Service
```

## 🏗️ Architecture Overview

```text
┌─────────────────┐    HTTP/REST    ┌──────────────────┐
│ Products Service│◄────────────────┤ Inventory Service│
│    (Port 8080)  │                 │   (Port 8081)    │
└─────────┬───────┘                 └─────────┬────────┘
          │                                   │
          ▼                                   ▼
    ┌──────────┐                        ┌──────────┐
    │PostgreSQL│                        │PostgreSQL│
    │products_db│                        │inventory_db│
    └──────────┘                        └──────────┘
          │
          ▼
      ┌─────┐
      │Redis│
      │Cache│
      └─────┘
```

### Key Features

- **Microservices Architecture**: Two independent services with clear boundaries
- **Service Communication**: HTTP-based communication with timeout handling
- **Caching Strategy**: Redis caching for improved performance
- **Concurrent Processing**: Worker pool pattern for bulk operations
- **Error Resilience**: Comprehensive error handling and timeout management

## 📋 Services Overview

### 🛍️ Products Service (Port 8080)

**Technology Stack:**

- Language: Go (Golang)
- Database: PostgreSQL
- Cache: Redis
- Port: 8080

**Core Features:**

- Complete CRUD operations for products
- Advanced search with filters (text, category, price range)
- Bulk update operations with concurrent processing
- Redis caching for performance optimization
- RESTful API design

#### Products API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/products` | Create a new product |
| `GET` | `/api/products/:id` | Get product by ID |
| `GET` | `/api/products` | List all products (paginated) |
| `PUT` | `/api/products/:id` | Update a product |
| `DELETE` | `/api/products/:id` | Delete a product |
| `GET` | `/api/products/search` | Advanced product search |
| `POST` | `/api/products/bulk-update` | Bulk update products |
| `GET` | `/api/health` | Health check |

#### Product Data Model

```json
{
  "id": "uuid",
  "name": "string",
  "description": "string",
  "price": "float64",
  "category": "string",
  "created_at": "timestamp",
  "updated_at": "timestamp"
}
```

#### Search Functionality

The `/api/products/search` endpoint supports:

- **Text search**: Product name and description
- **Category filter**: Filter by product category
- **Price range**: `min_price` and `max_price` parameters
- **Sorting**: By price or name
- **Pagination**: `page` and `limit` parameters

**Example:**

```bash
GET /api/products/search?q=laptop&category=electronics&min_price=500&max_price=2000&sort=price&page=1&limit=20
```

#### Bulk Update with Concurrency

Implements `POST /api/products/bulk-update` with:

- **Concurrent processing**: Uses goroutines with worker pool (10 workers max)
- **Batch operations**: Updates multiple products simultaneously
- **Results summary**: Returns success/failure statistics

**Request:**

```json
{
  "products": [
    {"id": "uuid1", "price": 999.99, "category": "electronics"},
    {"id": "uuid2", "price": 1499.99, "name": "Updated Product"}
  ]
}
```

**Response:**

```json
{
  "total": 100,
  "succeeded": 98,
  "failed": 2
}
```

#### Caching Strategy

- **Product details**: TTL 5 minutes
- **Search results**: Cached for performance
- **Cache invalidation**: Automatic on update/delete operations
- **Redis integration**: Seamless caching layer

### 📦 Inventory Service (Port 8081)

**Technology Stack:**

- Language: Go (Golang)
- Database: PostgreSQL (separate database)
- Port: 8081
- Communication: HTTP client to Products Service

**Core Features:**

- Stock level management
- Real-time availability checking
- Low stock monitoring
- Multi-product availability verification
- Service-to-service communication with timeout handling

#### Inventory API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/inventory` | Add inventory for a product |
| `GET` | `/api/inventory/:productId` | Get stock for a product |
| `PUT` | `/api/inventory/:productId` | Update stock level |
| `GET` | `/api/inventory/low-stock` | Get products with low stock (<10) |
| `GET` | `/api/inventory/check-availability` | Check stock for multiple products |
| `GET` | `/api/health` | Health check |

#### Inventory Data Model

```json
{
  "id": "uuid",
  "product_id": "uuid",
  "quantity": "integer",
  "warehouse_location": "string",
  "last_updated": "timestamp"
}
```

#### Key Feature: Check Availability

The `/api/inventory/check-availability` endpoint:

1. **Validates products**: Calls Products Service to verify product existence
2. **Checks stock**: Compares requested quantity with available stock
3. **Returns status**: Detailed availability information

**Request:**

```json
{
  "items": [
    {"product_id": "uuid1", "quantity": 5},
    {"product_id": "uuid2", "quantity": 3}
  ]
}
```

**Response:**

```json
{
  "available": true,
  "items": [
    {
      "product_id": "uuid1",
      "requested": 5,
      "available_stock": 50,
      "status": "available"
    },
    {
      "product_id": "uuid2",
      "requested": 3,
      "available_stock": 2,
      "status": "insufficient_stock"
    }
  ]
}
```

## 🔗 Microservices Communication

### HTTP Client Implementation

The Inventory Service uses a dedicated HTTP client to communicate with the Products Service:

```go
type ProductsClient struct {
    baseURL    string
    httpClient *http.Client
}

func (c *ProductsClient) GetProduct(ctx context.Context, productID string) (*Product, error) {
    // Makes HTTP GET request to Products Service
    // URL: http://products-service:8080/api/products/:id
}
```

### Timeout Strategy

All inter-service communications implement a 5-second timeout:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

product, err := productsClient.GetProduct(ctx, productID)
if err != nil {
    // Handle timeout or error gracefully
}
```

### Error Handling

Comprehensive error handling for various scenarios:

- **Service unreachable**: Connection errors
- **Request timeout**: > 5 seconds
- **Product not found**: 404 responses
- **Service errors**: 500 responses

**Example Error Response:**

```json
{
  "error": "unable to verify product: products service unavailable",
  "code": "SERVICE_UNAVAILABLE"
}
```

### Service Discovery

Environment variable-based configuration:

```bash
# Inventory Service environment variables
PRODUCTS_SERVICE_URL=http://products-service:8080
REQUEST_TIMEOUT=5s
```

## 🐳 Docker Configuration

The complete `docker-compose.yml` setup includes:

- **Two PostgreSQL databases**: Separate for each service
- **Redis cache**: For Products Service caching
- **Service networking**: Automatic service discovery
- **Health checks**: Ensuring service readiness

## 📁 Project Structure

```text
qcommerce/
├── products-service/
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── handlers/           # HTTP handlers
│   │   ├── models/            # Data models
│   │   ├── database/          # Database layer
│   │   ├── cache/            # Redis caching
│   │   ├── utils/            # Utilities & errors
│   │   └── logger/           # Logging
│   ├── migrations/           # Database migrations
│   ├── configs/             # Configuration
│   ├── Dockerfile
│   ├── go.mod
│   └── README.md
│
├── inventory-service/
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── handlers/
│   │   ├── models/
│   │   ├── database/
│   │   └── clients/
│   │       └── products_client.go  # Service communication
│   ├── migrations/
│   ├── configs/
│   ├── Dockerfile
│   ├── go.mod
│   └── README.md
│
├── docker-compose.yml
└── README.md
```

## 🔧 API Examples

### Products Service Examples

#### Create a Product

```bash
curl -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Gaming Laptop",
    "description": "High-performance gaming laptop with RTX 4080",
    "price": 1599.99,
    "category": "electronics"
  }'
```

#### Search Products

```bash
# Search electronics with price filter
curl "http://localhost:8080/api/products/search?q=laptop&category=electronics&min_price=1000&max_price=2000&sort=price&page=1&limit=10"
```

#### Bulk Update Products

```bash
curl -X POST http://localhost:8080/api/products/bulk-update \
  -H "Content-Type: application/json" \
  -d '{
    "products": [
      {"id": "uuid1", "price": 1499.99},
      {"id": "uuid2", "price": 899.99, "category": "computers"}
    ]
  }'
```

### Inventory Service Examples

#### Add Inventory

```bash
curl -X POST http://localhost:8081/api/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "uuid",
    "quantity": 100,
    "warehouse_location": "A1-B2"
  }'
```

#### Check Multi-Product Availability

```bash
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"product_id": "uuid1", "quantity": 5},
      {"product_id": "uuid2", "quantity": 2}
    ]
  }'
```

#### Get Low Stock Items

```bash
curl http://localhost:8081/api/inventory/low-stock
```

## 🧪 Testing Scenarios

### Comprehensive Test Scenarios

#### Scenario 1: Happy Path ✅

```bash
# Step 1: Create a product
curl -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Gaming Mouse","price":79.99,"category":"electronics"}'

# Step 2: Add inventory (use product ID from step 1)
curl -X POST http://localhost:8081/api/inventory \
  -H "Content-Type: application/json" \
  -d '{"product_id":"<product-id>","quantity":50,"warehouse_location":"A1"}'

# Step 3: Check availability
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{"items":[{"product_id":"<product-id>","quantity":5}]}'

# Expected: SUCCESS - Product exists, sufficient stock available
```

#### Scenario 2: Product Not Found ❌

```bash
# Check availability for non-existent product
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{"items":[{"product_id":"non-existent-uuid","quantity":1}]}'

# Expected: Error from Inventory Service
# Response: {"error": "product not found", "code": "PRODUCT_NOT_FOUND"}
```

#### Scenario 3: Insufficient Stock ⚠️

```bash
# Request more than available stock
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{"items":[{"product_id":"<product-id>","quantity":100}]}'

# Expected: Insufficient stock warning
# Response: {"available": false, "status": "insufficient_stock"}
```

#### Scenario 4: Service Communication Failure 🔥

```bash
# Stop Products Service
docker-compose stop products-service

# Try availability check
curl -X GET http://localhost:8081/api/inventory/check-availability \
  -H "Content-Type: application/json" \
  -d '{"items":[{"product_id":"any-uuid","quantity":1}]}'

# Expected: HTTP 503 "Products service unavailable"
# Response: {"error": "unable to verify product: products service unavailable", "code": "SERVICE_UNAVAILABLE"}

# Restart service
docker-compose start products-service
```

#### Scenario 5: Timeout Testing ⏱️

```bash
# Simulate slow Products Service (requires code modification for testing)
# Expected: Request timeout after 5 seconds
# Response: {"error": "request timeout", "code": "TIMEOUT"}
```

## 🎯 Design Decisions

### Why Separate Services?

- **Single Responsibility**: Each service has a clear, focused purpose
- **Independent Scaling**: Services can scale based on different demands
- **Technology Flexibility**: Each service can use optimal technology stack
- **Fault Isolation**: Failure in one service doesn't crash the entire system

### Communication Strategy

- **HTTP REST**: Simple, widely understood, easy to debug
- **Synchronous**: Appropriate for real-time availability checks
- **Circuit Breaker Pattern**: Prevents cascade failures (future enhancement)

### Timeout Strategy

- **5-second timeout**: Balance between responsiveness and reliability
- **Context propagation**: Proper cancellation handling
- **Graceful degradation**: Meaningful error responses

### Error Handling Approach

- **Domain-specific errors**: Clear error codes and messages
- **Proper HTTP status codes**: RESTful error responses
- **Logging**: Comprehensive logging for debugging
- **Client-friendly**: Actionable error messages

### Caching Strategy

- **Product caching**: Reduces database load for frequently accessed items
- **TTL-based expiration**: Ensures data freshness
- **Cache invalidation**: Maintains data consistency

## 🚀 Production Considerations

### Performance Optimizations

- **Database indexing**: Optimized queries for search and filtering
- **Connection pooling**: Efficient database connections
- **Worker pools**: Concurrent processing for bulk operations
- **Redis caching**: Reduced latency for frequent operations

### Monitoring & Observability

- **Health checks**: Service health monitoring
- **Structured logging**: Centralized log aggregation ready
- **Metrics endpoints**: Performance monitoring integration
- **Error tracking**: Comprehensive error reporting

### Security Features

- **Input validation**: Request data validation
- **SQL injection prevention**: Prepared statements
- **Error sanitization**: No sensitive data in error responses
- **Timeout protection**: DoS attack prevention

### Scalability Features

- **Stateless design**: Horizontal scaling ready
- **Database migrations**: Schema evolution support
- **Environment configuration**: Multi-environment deployment
- **Container optimization**: Efficient Docker images

## ✅ Success Checklist

### Products Service

- [x] All CRUD endpoints functional
- [x] Advanced search with multiple filters
- [x] Bulk update with goroutine worker pool
- [x] Redis caching implementation
- [x] Health check endpoint
- [x] Database migrations
- [x] Input validation
- [x] Error handling

### Inventory Service

- [x] Basic CRUD operations
- [x] Multi-product availability checking
- [x] Products Service communication
- [x] 5-second timeout implementation
- [x] Service failure handling
- [x] Low stock monitoring
- [x] Health check endpoint

### Integration

- [x] Docker Compose multi-service setup
- [x] Inter-service HTTP communication
- [x] Timeout and error handling
- [x] Service discovery via environment variables
- [x] Separate PostgreSQL databases
- [x] Redis caching layer

### Documentation

- [x] Comprehensive README with examples
- [x] API documentation with curl examples
- [x] Architecture diagrams
- [x] Test scenarios documentation
- [x] Design decisions explained
- [x] Production considerations

## 🎉 What This Demonstrates

### Go Expertise

- **Goroutines & Concurrency**: Worker pool pattern in bulk updates
- **Context Usage**: Proper timeout and cancellation handling
- **Error Handling**: Comprehensive error management
- **HTTP Clients**: Inter-service communication
- **Database Integration**: PostgreSQL with proper migrations
- **Testing**: Comprehensive test scenarios

### Microservices Architecture

- **Service Decomposition**: Clear service boundaries
- **Communication Patterns**: HTTP-based service interaction
- **Failure Handling**: Timeout and error resilience
- **Data Isolation**: Separate databases per service

### Production Readiness

- **Docker Containerization**: Multi-container orchestration
- **Configuration Management**: Environment-based config
- **Monitoring**: Health checks and logging
- **Performance**: Caching and concurrent processing
- **Security**: Input validation and prepared statements

