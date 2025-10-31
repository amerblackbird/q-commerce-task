package database

import (
	"context"
	"database/sql"
	"qcommerce-inventory-service/internal/models"
)

// InventoryRepository defines the interface for inventory data persistence
type InventoryRepository interface {
	// CreateInventory creates a new inventory entry
	CreateInventory(ctx context.Context, req *models.CreateInventoryRequest) (*models.Inventory, error)

	// GetInventoryByProductID retrieves inventory by product ID
	GetInventoryByProductID(ctx context.Context, productID string) (*models.Inventory, error)

	// GetInventoryById retrieves inventory by ID
	GetInventoryById(ctx context.Context, id string) (*models.Inventory, error)

	// UpdateInventory updates an existing inventory entry
	UpdateInventory(ctx context.Context, productID string, req *models.UpdateInventoryRequest) (*models.Inventory, error)

	// DeleteInventory removes inventory by product ID
	DeleteInventory(ctx context.Context, productID string) error

	// AdjustStock adjusts stock quantity (positive or negative adjustment)
	AdjustStock(ctx context.Context, productID string, adjustment int) (*models.Inventory, error)

	// ListProducts retrieves products with filtering and pagination
	ListInventories(ctx context.Context, options models.PaginationOption[models.InventoryFilter]) (*models.Pagination[models.Inventory], error)

	// Close closes database connections and prepared statements
	Close() error

	// GetDBClient returns the underlying database client
	GetDBClient() *sql.DB
}

// InventoryService defines the interface for inventory management
type InventoryService interface {
	// CreateInventory creates a new inventory entry
	CreateInventory(ctx context.Context, req *models.CreateInventoryRequest) (*models.Inventory, error)

	// ListProducts retrieves products with filtering and pagination
	ListInventories(ctx context.Context, options models.PaginationOption[models.InventoryFilter]) (*models.Pagination[models.Inventory], error)

	// GetInventoryById retrieves inventory by ID
	GetInventoryById(ctx context.Context, id string) (*models.Inventory, error)

	// GetInventoryByProductID retrieves inventory by product ID
	GetInventoryByProductID(ctx context.Context, productID string) (*models.Inventory, error)

	// UpdateInventory updates an existing inventory entry
	UpdateInventory(ctx context.Context, id string, req *models.UpdateInventoryRequest) (*models.Inventory, error)

	// DeleteInventory removes inventory by product ID
	DeleteInventory(ctx context.Context, productID string) error


	// AdjustStock adjusts stock quantity (positive or negative adjustment)
	AdjustStock(ctx context.Context, productID string, adjustment int) (*models.Inventory, error)

	// CheckStockAvailability checks the stock availability for a list of items
	CheckStockAvailability(ctx context.Context, request *models.StockAvailabilityRequest) (*models.StockAvailabilityResponse, error)

	// HealthCheck performs a health check on the service
	HealthCheck(ctx context.Context) map[string]string
}
