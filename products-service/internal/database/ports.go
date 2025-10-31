package database

import (
	"context"
	"database/sql"
	"qcommerce-products-service/internal/models"
)

// ProductsRepository defines the interface for product data persistence
type ProductsRepository interface {
	// Create creates a new product
	CreateProduct(ctx context.Context, req *models.CreateProductRequest) (*models.Product, error)

	// Eetrieves a product by ID
	GetProductById(ctx context.Context, productId string) (*models.Product, error)

	// Update updates an existing product
	UpdateProduct(ctx context.Context, productId string, req *models.UpdateProductRequest) (*models.Product, error)

	// Delete removes a product by ID
	DeleteProduct(ctx context.Context, productId string) error

	// List retrieves vehicle brands with filtering and pagination
	ListProducts(ctx context.Context, options models.PaginationOption[models.ProductFilter]) (*models.Pagination[models.Product], error)

	// BulkUpdateProducts updates multiple products at once
	BulkUpdateProducts(ctx context.Context, req *models.BulkUpdateProductRequest) error

	// GetDBClient returns the database client
	GetDBClient() *sql.DB

	// Close closes the database connection
	Close() error
}

// ProductsService defines the interface for products management
type ProductsService interface {
	// CreateProduct creates a new product
	CreateProduct(ctx context.Context, req *models.CreateProductRequest) (*models.Product, error)

	// GetProductById retrieves a product by ID
	GetProductById(ctx context.Context, productId string) (*models.Product, error)

	// UpdateProduct updates an existing product
	UpdateProduct(ctx context.Context, productId string, req *models.UpdateProductRequest) (*models.Product, error)

	// DeleteProduct removes a product by ID
	DeleteProduct(ctx context.Context, productId string) error

	// ListProducts retrieves products with filtering and pagination
	ListProducts(ctx context.Context, options models.PaginationOption[models.ProductFilter]) (*models.Pagination[models.Product], error)

	// BulkUpdateProducts updates multiple products at once
	BulkUpdateProducts(ctx context.Context, req *models.BulkUpdateProductRequest) (*models.BulkUpdateProductResponse, error)

	// HealthCheck performs a health check on the service
	HealthCheck(ctx context.Context) map[string]string
}
