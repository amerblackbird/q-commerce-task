# Products Service

A Go microservice for managing products in the qcommerce e-commerce platform. Built with PostgreSQL, Redis caching, and REST API endpoints.

## Features

- **CRUD Operations**: Create, read, update, and delete products
- **Search & Filtering**: Product search with price and category filters
- **Pagination & Sorting**: Configurable pagination with multi-field sorting
- **Bulk Operations**: Batch product updates
- **Caching Layer**: Redis-based caching for performance
- **Health Monitoring**: Health checks for database and Redis
- **Input Validation**: Request validation with detailed error messages
- **Structured Logging**: Zap logger with JSON output
- **Docker Support**: Containerized deployment

## Technology Stack

- **Runtime**: Go 1.21+
- **Database**: PostgreSQL with UUID extension
- **Cache**: Redis
- **Router**: Gorilla Mux
- **Validation**: go-playground/validator
- **Logging**: Uber Zap
- **Containerization**: Docker

## API Endpoints

### Product Management

#### Get Product by ID

```http
GET /api/products/{id}
```

**Response:**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Premium Coffee Beans",
  "description": "High-quality arabica coffee beans",
  "price": 24.99,
  "category": "beverages",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### List Products

```http
GET /api/products?limit=20&offset=0&sort_by=name+asc
```

**Query Parameters:**

- `limit` (optional): Items per page (max 100, default 20)
- `offset` (optional): Items to skip (default 0)
- `sort_by` (optional): Sort fields (format: `field+direction`)
- `query` (optional): Search in name/description
- `category` (optional): Filter by category
- `min_price` (optional): Minimum price filter
- `max_price` (optional): Maximum price filter

**Available Sort Fields:**

- `name`, `price`, `category`, `created_at`, `updated_at`

**Response:**

```json
{
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "Premium Coffee Beans",
      "description": "High-quality arabica coffee beans",
      "price": 24.99,
      "category": "beverages",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "pagination": {
    "limit": 20,
    "offset": 0,
    "total": 1,
    "has_more": false
  }
}
```

#### Create Product

```http
POST /api/products
```

**Request Body:**

```json
{
  "name": "Premium Coffee Beans",
  "description": "High-quality arabica coffee beans",
  "price": 24.99,
  "category": "beverages"
}
```

**Validation Rules:**

- `name`: Required, 2-255 characters
- `description`: Required, 3-1000 characters
- `price`: Required, must be > 0 and < 1,000,000
- `category`: Required, minimum 1 character

#### Update Product

```http
PUT /api/products/{id}
```

**Request Body:** Same as create product (all fields optional)

#### Delete Product

```http
DELETE /api/products/{id}
```

**Response:** 204 No Content

#### Search Products

```http
GET /api/products/search?query=coffee&category=beverages&min_price=10&max_price=50
```

Same parameters and response as List Products.

#### Bulk Update Products

```http
POST /api/products/bulk-update
```

**Request Body:**

```json
{
  "updates": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "price": 23.99
    },
    {
      "id": "550e8400-e29b-41d4-a716-446655440001",
      "category": "premium-beverages"
    }
  ]
}
```

### Health Check

```http
GET /api/health
```

**Response:**

```json
{
  "service": "products-service",
  "version": "1.0.0",
  "status": "healthy",
  "database": "connected",
  "redis": "connected"
}
```

## Data Models

### Product

```go
type Product struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Description string    `json:"description"`
    Price       float64   `json:"price"`
    Category    string    `json:"category"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

## Environment Configuration

```bash
# Server
SERVER_HOST=localhost
SERVER_PORT=8080
API_PREFIX=/api

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=products_db
DB_SSL_MODE=disable

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# Cache
CACHE_TTL=300

# Services
INVENTORY_SERVICE_URL=http://localhost:8081
```

## Database Schema

```sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    price DECIMAL(10,2) NOT NULL CHECK (price > 0),
    category VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Trigger for updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_products_updated_at 
    BEFORE UPDATE ON products 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Indexes
CREATE INDEX idx_products_category ON products(category);
CREATE INDEX idx_products_price ON products(price);
CREATE INDEX idx_products_name ON products(name);
```

## Error Handling

**HTTP Status Codes:**

- `200` - Success
- `201` - Created  
- `204` - No Content
- `400` - Bad Request (validation errors)
- `404` - Not Found
- `500` - Internal Server Error

**Error Response:**

```json
{
  "error": "Validation failed",
  "details": [
    {
      "field": "price",
      "message": "must be greater than 0"
    }
  ]
}
```

## Development

### Prerequisites

- Go 1.21+
- PostgreSQL 12+
- Redis 6+

### Local Setup

1. Clone the repository
2. Configure environment variables in `.env`
3. Start PostgreSQL and Redis
4. Run database migrations
5. Start the service: `go run cmd/server/main.go`

## Architecture

The service follows a layered architecture:

- **HTTP Handlers**: Request/response handling and validation
- **Service Layer**: Business logic and orchestration  
- **Repository Layer**: Data access and persistence
- **Cache Layer**: Redis-based caching
- **Models**: Data structures and validation rules

## Dependencies

Key external dependencies:

- `github.com/gorilla/mux` - HTTP routing
- `github.com/go-playground/validator/v10` - Input validation
- `go.uber.org/zap` - Structured logging
- `github.com/lib/pq` - PostgreSQL driver
- `github.com/redis/go-redis/v9` - Redis client
