package database

import (
	"context"
	"fmt"
	"qcommerce-products-service/internal/cache"
	"qcommerce-products-service/internal/logger"
	"qcommerce-products-service/internal/models"
	"sync"
)

type ProductsPostgresServices struct {
	repository   ProductsRepository
	cacheService cache.CacheService
	logger       logger.Logger
}

// NewProductsPostgresServices creates a new ProductsPostgresServices
func NewProductsPostgresServices(
	repository ProductsRepository,
	cacheService cache.CacheService,
	logger logger.Logger) ProductsService {
	return &ProductsPostgresServices{
		repository:   repository,
		cacheService: cacheService,
		logger:       logger,
	}
}

func (s *ProductsPostgresServices) CreateProduct(ctx context.Context, req *models.CreateProductRequest) (*models.Product, error) {
	product, err := s.repository.CreateProduct(ctx, req)
	if err != nil {
		return nil, err
	}

	// Cache the newly created product
	cacheKey := fmt.Sprintf("products:%s", product.ID)

	// ttl must be 5 minutes
	err = s.cacheService.Set(ctx, cacheKey, product, nil)
	if err != nil {
		s.logger.Error("Failed to cache product:", err)
	}

	return product, nil
}

func (s *ProductsPostgresServices) GetProductById(ctx context.Context, productId string) (*models.Product, error) {
	// Check cache first
	var product *models.Product
	cacheKey := fmt.Sprintf("products:%s", productId)
	err := s.cacheService.Get(ctx, cacheKey, &product)
	if err == nil && product != nil {
		return product, nil
	}

	return s.repository.GetProductById(ctx, productId)
}

func (s *ProductsPostgresServices) UpdateProduct(ctx context.Context, productId string, req *models.UpdateProductRequest) (*models.Product, error) {
	resutlt, err := s.repository.UpdateProduct(ctx, productId, req)
	if err != nil {
		return nil, err
	}
	// Invalidate cache
	cacheKey := fmt.Sprintf("products:%s", productId)
	s.cacheService.Delete(ctx, cacheKey)
	return resutlt, nil
}

func (s *ProductsPostgresServices) DeleteProduct(ctx context.Context, productId string) error {
	// Invalidate cache
	cacheKey := fmt.Sprintf("products:%s", productId)
	err := s.cacheService.Delete(ctx, cacheKey)
	if err != nil {
		return err
	}

	err = s.repository.DeleteProduct(ctx, productId)
	if err != nil {
		return err
	}
	return nil
}

func (s *ProductsPostgresServices) ListProducts(ctx context.Context, options models.PaginationOption[models.ProductFilter]) (*models.Pagination[models.Product], error) {
	return s.repository.ListProducts(ctx, options)
}

// main executes a batch processing system that runs tasks concurrently with controlled parallelism.
// It processes tasks in batches of up to 10 workers, ensuring no more than maxWorkers
// goroutines run simultaneously. Each batch completes before the next one starts.
//
// The function:
// - Divides tasks into batches based on maxWorkers limit
// - Launches goroutines for each task within a batch
// - Tracks total, succeeded, and failed task counts with mutex protection
// - Waits for each batch to complete before starting the next
// - Prints progress information for each batch
// - Displays a final summary with success rate statistics
//
// Task execution is handled by doSomething(workerID, taskID) where workerID
// is calculated as taskID % maxWorkers to distribute work among available workers.
func (s *ProductsPostgresServices) BulkUpdateProducts(ctx context.Context, req *models.BulkUpdateProductRequest) (*models.BulkUpdateProductResponse, error) {
	s.logger.Info("Starting bulk update of products", " total products:", len(req.Products))
	var mu sync.Mutex // Mutex to protect shared counters
	totalTasks := 0
	succededTasks := 0
	failedTasks := 0

	numberOfTask := len(req.Products)
	maxWorkers := 10        // Maximum number of concurrent workers
	batchSize := maxWorkers // Size of each batch

	for batch := 0; batch < numberOfTask; batch += batchSize {
		s.logger.Info("Starting new batch",
			"batch_start", batch,
			"batch_end", min(batch+batchSize-1, numberOfTask-1))
		var wg sync.WaitGroup

		// Process one batch
		end := min(batch+batchSize, numberOfTask)

		for i := batch; i < end; i++ {
			wg.Add(1)
			go func(taskID int) {
				defer wg.Done()

				mu.Lock()
				totalTasks++
				mu.Unlock()

				result, err := s.repository.UpdateProduct(ctx, req.Products[taskID].ID, &models.UpdateProductRequest{
					Name:        req.Products[taskID].Name,
					Description: req.Products[taskID].Description,
					Price:       req.Products[taskID].Price,
				})

				if result != nil {
					// Update cache with new product data
					s.logger.Info("Updated product", "product_id", result.ID)
					cacheKey := fmt.Sprintf("products:%s", result.ID)
					er := s.cacheService.Set(ctx, cacheKey, result, nil)
					if er != nil {
						s.logger.Error("Failed to cache updated product:", err)
						er := s.cacheService.Delete(ctx, cacheKey)
						if er != nil {
							s.logger.Error("Failed to delete product from cache after set failure:", err)
						}
					}
				}

				mu.Lock()
				if err != nil {
					failedTasks++
					s.logger.Error("Failed to update product:", err)
				} else {
					succededTasks++
				}
				mu.Unlock()
			}(i)
		}

		wg.Wait() // Wait for current batch to complete
		s.logger.Info("Batch completed",
			"batch_start", batch,
			"batch_end", end-1)
	}

	s.logger.Info("Bulk update completed",
		"total", totalTasks,
		"succeeded", succededTasks,
		"failed", failedTasks,
		"success_rate", fmt.Sprintf("%.2f%%", float64(succededTasks)/float64(totalTasks)*100))

	return &models.BulkUpdateProductResponse{
		Total:    totalTasks,
		Succeded: succededTasks,
		Failed:   failedTasks,
	}, nil
}

func (s *ProductsPostgresServices) HealthCheck(ctx context.Context) map[string]string {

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
