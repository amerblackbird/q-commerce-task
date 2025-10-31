package database

import (
	"context"
	"fmt"
	"net/http"
	"qcommerce-inventory-service/internal/cache"
	"qcommerce-inventory-service/internal/clients"
	"qcommerce-inventory-service/internal/logger"
	"qcommerce-inventory-service/internal/models"
	"qcommerce-inventory-service/internal/utils"
)

type InventoryPostgresService struct {
	repository   InventoryRepository
	productsRepo clients.ProductsRepository
	cacheService cache.CacheService
	logger       logger.Logger
}

// NewInventoryPostgresService creates a new InventoryPostgresService
func NewInventoryPostgresService(
	repository InventoryRepository,
	productsRepo clients.ProductsRepository,
	cacheService cache.CacheService,
	logger logger.Logger) InventoryService {
	return &InventoryPostgresService{
		repository:   repository,
		productsRepo: productsRepo,
		cacheService: cacheService,
		logger:       logger,
	}
}

func (s *InventoryPostgresService) CreateInventory(ctx context.Context, req *models.CreateInventoryRequest) (*models.Inventory, error) {
	// Check if inventory already exists
	existingInventory, err := s.repository.GetInventoryByProductID(ctx, req.ProductID)
	if err == nil && existingInventory != nil {
		return nil, utils.NewDomainErrorWithStatus(
			utils.ResourceAlreadyExistsError,
			"Inventory already exists for this product",
			nil,
			http.StatusConflict,
		)
	}

	// Check if product exists
	_, err = s.productsRepo.GetProduct(ctx, req.ProductID)
	if err != nil {
		return nil, err
	}

	inventory, err := s.repository.CreateInventory(ctx, req)
	if err != nil {
		return nil, err
	}

	// Cache the newly created inventory
	cacheKey := fmt.Sprintf("inventory:%s", inventory.ProductID)

	// ttl must be 5 minutes
	err = s.cacheService.Set(ctx, cacheKey, inventory, nil)
	if err != nil {
		s.logger.Error("Failed to cache inventory:", err)
	}

	return inventory, nil
}

func (s *InventoryPostgresService) GetInventoryById(ctx context.Context, ProductID string) (*models.Inventory, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("inventory:%s", ProductID)

	// ttl must be 5 minutes
	var inventory *models.Inventory
	err := s.cacheService.Get(ctx, cacheKey, &inventory)
	if err == nil && inventory != nil {
		return inventory, nil
	}

	return s.repository.GetInventoryById(ctx, ProductID)
}

func (s *InventoryPostgresService) GetInventoryByProductID(ctx context.Context, productID string) (*models.Inventory, error) {
	// Check cache first
	var inventory *models.Inventory
	cacheKey := fmt.Sprintf("inventory:%s", productID)
	err := s.cacheService.Get(ctx, cacheKey, &inventory)
	if err == nil && inventory != nil {
		return inventory, nil
	}

	inventory, err = s.repository.GetInventoryByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}

	// Cache the retrieved inventory
	err = s.cacheService.Set(ctx, cacheKey, inventory, nil)
	if err != nil {
		s.logger.Error("Failed to cache inventory:", err)
	}

	return inventory, nil
}

func (s *InventoryPostgresService) UpdateInventory(ctx context.Context, id string, req *models.UpdateInventoryRequest) (*models.Inventory, error) {
	result, err := s.repository.UpdateInventory(ctx, id, req)
	if err != nil {
		return nil, err
	}

	// Update cache
	cacheKey := fmt.Sprintf("inventory:%s", id)
	err = s.cacheService.Set(ctx, cacheKey, result, nil)
	if err != nil {
		s.logger.Error("Failed to update inventory cache:", err)
		// If caching fails, delete from cache to avoid stale data
		s.cacheService.Delete(ctx, cacheKey)
	}

	return result, nil
}

func (s *InventoryPostgresService) DeleteInventory(ctx context.Context, productID string) error {
	// Invalidate cache first
	cacheKey := fmt.Sprintf("inventory:%s", productID)
	err := s.cacheService.Delete(ctx, cacheKey)
	if err != nil {
		s.logger.Error("Failed to delete inventory from cache:", err)
	}

	err = s.repository.DeleteInventory(ctx, productID)
	if err != nil {
		return err
	}

	return nil
}

func (s *InventoryPostgresService) AdjustStock(ctx context.Context, productID string, adjustment int) (*models.Inventory, error) {
	result, err := s.repository.AdjustStock(ctx, productID, adjustment)
	if err != nil {
		return nil, err
	}

	// Update cache with new inventory data
	cacheKey := fmt.Sprintf("inventory:%s", productID)
	err = s.cacheService.Set(ctx, cacheKey, result, nil)
	if err != nil {
		s.logger.Error("Failed to update inventory cache after stock adjustment:", err)
		// If caching fails, delete from cache to avoid stale data
		s.cacheService.Delete(ctx, cacheKey)
	}

	return result, nil
}

func (s *InventoryPostgresService) CheckStockAvailability(ctx context.Context, request *models.StockAvailabilityRequest) (*models.StockAvailabilityResponse, error) {

	response := &models.StockAvailabilityResponse{
		Available: true, // assume all items are available initially
		Items:     []models.StockAvailabilityItemResponse{},
	}

	for _, item := range request.Items {
		inventory, err := s.GetInventoryByProductID(ctx, item.ProductID)
		availableStock := 0
		if err == nil && inventory != nil {
			availableStock = inventory.Quantity
		}

		status := "out_of_stock"
		if err != nil {
			status = "not_found"
			response.Available = false
		} else if availableStock >= item.Quantity {
			status = "available"
		} else if availableStock > 0 {
			status = "insufficient_stock"
			response.Available = false
		} else {
			response.Available = false
		}

		response.Items = append(response.Items, models.StockAvailabilityItemResponse{
			ProductID:         item.ProductID,
			RequestedQuantity: item.Quantity,
			AvailableStock:    availableStock,
			Status:            status,
		})
	}


	return response, nil
}

func (s *InventoryPostgresService) ListInventories(ctx context.Context, options models.PaginationOption[models.InventoryFilter]) (*models.Pagination[models.Inventory], error) {
	return s.repository.ListInventories(ctx, options)
}

func (s *InventoryPostgresService) HealthCheck(ctx context.Context) map[string]string {
	redisStatus := "healthy"
	if err := s.cacheService.Ping(ctx); err != nil {
		redisStatus = "unhealthy"
		s.logger.Error("Redis health check failed:", err)
	}

	dbStatus := "healthy"
	db := s.repository.GetDBClient()
	if err := db.PingContext(ctx); err != nil {
		dbStatus = "unhealthy"
		s.logger.Error("Database health check failed:", err)
	}

	status := "healthy"
	if redisStatus == "unhealthy" || dbStatus == "unhealthy" {
		status = "unhealthy"
	}

	return map[string]string{
		"status":   status,
		"database": dbStatus,
		"redis":    redisStatus,
	}
}
