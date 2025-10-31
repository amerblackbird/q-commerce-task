package database

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"qcommerce-inventory-service/internal/logger"
	"qcommerce-inventory-service/internal/models"
	"qcommerce-inventory-service/internal/utils"
	"strings"
)

type InventoryPostgresRepository struct {
	db                        *sql.DB
	logger                    logger.Logger
	createInventoryStmt       *sql.Stmt
	getInventoryByIdStmt      *sql.Stmt
	getInventoryByProductStmt *sql.Stmt
	updateInventoryStmt       *sql.Stmt
	deleteInventoryStmt       *sql.Stmt
	getLowStockStmt           *sql.Stmt
}

// NewInventoryPostgresRepository creates a new InventoryPostgresRepository with prepared statements
func NewInventoryPostgresRepository(db *sql.DB, logger logger.Logger) InventoryRepository {
	repo := &InventoryPostgresRepository{
		db:     db,
		logger: logger,
	}

	// Initialize prepared statements
	if err := repo.initPreparedStatements(); err != nil {
		logger.Error("Failed to initialize prepared statements", "error", err)
		return nil
	}

	return repo
}

// initPreparedStatements prepares all SQL statements for reuse
func (r *InventoryPostgresRepository) initPreparedStatements() error {
	var err error

	// Create inventory statement
	r.createInventoryStmt, err = r.db.Prepare(`
		INSERT INTO inventories (product_id, quantity, warehouse_location) 
		VALUES ($1, $2, $3) 
		RETURNING id, product_id, quantity, warehouse_location, created_at, updated_at
	`)
	if err != nil {
		return utils.NewDomainError(
			utils.DatabaseConnectionError,
			"failed to prepare create inventory statement",
			err,
		)
	}

	// Get inventory by ID statement
	r.getInventoryByIdStmt, err = r.db.Prepare(`
		SELECT id, product_id, quantity, warehouse_location, created_at, updated_at 
		FROM inventories 
		WHERE id = $1
	`)
	if err != nil {
		return utils.NewDomainError(
			utils.DatabaseConnectionError,
			"failed to prepare get inventory by ID statement",
			err,
		)
	}

	// Get inventory by product ID statement
	r.getInventoryByProductStmt, err = r.db.Prepare(`
		SELECT id, product_id, quantity, warehouse_location, created_at, updated_at 
		FROM inventories 
		WHERE product_id = $1
	`)
	if err != nil {
		return utils.NewDomainError(
			utils.DatabaseConnectionError,
			"failed to prepare get inventory by product ID statement",
			err,
		)
	}

	// Update inventory statement
	r.updateInventoryStmt, err = r.db.Prepare(`
		UPDATE inventories SET 
			quantity = COALESCE($1, quantity), 
			warehouse_location = COALESCE($2, warehouse_location),
			updated_at = NOW() 
		WHERE id = $3 
		RETURNING id, product_id, quantity, warehouse_location, created_at, updated_at
	`)
	if err != nil {
		return utils.NewDomainError(
			utils.DatabaseConnectionError,
			"failed to prepare update inventory statement",
			err,
		)
	}

	// Delete inventory statement
	r.deleteInventoryStmt, err = r.db.Prepare(`DELETE FROM inventories WHERE id = $1`)
	if err != nil {
		return utils.NewDomainError(
			utils.DatabaseConnectionError,
			"failed to prepare delete inventory statement",
			err,
		)
	}

	// Get low stock items statement (quantity < 10)
	r.getLowStockStmt, err = r.db.Prepare(`
		SELECT id, product_id, quantity, warehouse_location, created_at, updated_at 
		FROM inventories 
		WHERE quantity < $1
		ORDER BY quantity ASC
	`)
	if err != nil {
		return utils.NewDomainError(
			utils.DatabaseConnectionError,
			"failed to prepare get low stock statement",
			err,
		)
	}

	return nil
}

// CreateInventory creates a new inventory entry in the database using prepared statement
func (r *InventoryPostgresRepository) CreateInventory(ctx context.Context, req *models.CreateInventoryRequest) (*models.Inventory, error) {
	row := r.createInventoryStmt.QueryRowContext(ctx, req.ProductID, req.Quantity, req.WarehouseLocation)

	var inventory models.Inventory
	err := row.Scan(&inventory.ID, &inventory.ProductID, &inventory.Quantity, &inventory.WarehouseLocation, &inventory.CreatedAt, &inventory.UpdatedAt)
	if err != nil {
		r.logger.Error("Failed to create inventory", "error", err)
		return nil, utils.NewDomainError(utils.UnableToCreateError, "Failed to create inventory", err)
	}
	return &inventory, nil
}

// GetInventoryById retrieves inventory by ID from the database using prepared statement
func (r *InventoryPostgresRepository) GetInventoryById(ctx context.Context, id string) (*models.Inventory, error) {
	row := r.getInventoryByIdStmt.QueryRowContext(ctx, id)

	var inventory models.Inventory
	err := row.Scan(&inventory.ID, &inventory.ProductID, &inventory.Quantity, &inventory.WarehouseLocation, &inventory.CreatedAt, &inventory.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, utils.NewDomainErrorWithStatus(utils.ResourceNotFoundError, "Inventory not found", err, http.StatusNotFound)
		}
		r.logger.Error("Failed to get inventory by ID", "error", err, "id", id)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to fetch inventory", err)
	}
	return &inventory, nil
}

// GetInventoryByProductID retrieves inventory by product ID from the database using prepared statement
func (r *InventoryPostgresRepository) GetInventoryByProductID(ctx context.Context, productID string) (*models.Inventory, error) {
	row := r.getInventoryByProductStmt.QueryRowContext(ctx, productID)

	var inventory models.Inventory
	err := row.Scan(&inventory.ID, &inventory.ProductID, &inventory.Quantity, &inventory.WarehouseLocation, &inventory.CreatedAt, &inventory.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, utils.NewDomainError(utils.ResourceNotFoundError, "Inventory not found", err)
		}
		r.logger.Error("Failed to get inventory", "error", err, "productID", productID)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to fetch inventory", err)
	}
	return &inventory, nil
}

// UpdateInventory updates an existing inventory in the database using prepared statement
func (r *InventoryPostgresRepository) UpdateInventory(ctx context.Context, id string, req *models.UpdateInventoryRequest) (*models.Inventory, error) {
	row := r.updateInventoryStmt.QueryRowContext(ctx, req.Quantity, req.WarehouseLocation, id)

	var inventory models.Inventory
	err := row.Scan(&inventory.ID, &inventory.ProductID, &inventory.Quantity, &inventory.WarehouseLocation, &inventory.CreatedAt, &inventory.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, utils.NewDomainError(utils.ResourceNotFoundError, "Inventory not found for update", err)
		}
		r.logger.Error("Failed to update inventory", "error", err, "id", id)
		return nil, utils.NewDomainError(utils.UnableToUpdateError, "Failed to update inventory", err)
	}
	return &inventory, nil
}

// DeleteInventory deletes an inventory by product ID from the database using prepared statement
func (r *InventoryPostgresRepository) DeleteInventory(ctx context.Context, id string) error {
	result, err := r.deleteInventoryStmt.ExecContext(ctx, id)
	if err != nil {
		r.logger.Error("Failed to delete inventory", "error", err, "productID", id)
		return utils.NewDomainError(utils.UnableToDeleteError, "Failed to delete inventory", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		r.logger.Error("Failed to get rows affected", "error", err)
		return utils.NewDomainError(utils.DatabaseConnectionError, "Database error occurred", err)
	}

	if rowsAffected == 0 {
		return utils.NewDomainError(utils.ResourceNotFoundError, "Inventory not found for deletion", sql.ErrNoRows)
	}

	return nil
}

// GetLowStockItems returns inventory items with stock below the specified threshold
func (r *InventoryPostgresRepository) GetLowStockItems(ctx context.Context, threshold int) ([]*models.Inventory, error) {
	rows, err := r.getLowStockStmt.QueryContext(ctx, threshold)
	if err != nil {
		r.logger.Error("Failed to get low stock items", "error", err)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to fetch low stock items", err)
	}
	defer rows.Close()

	inventories := []*models.Inventory{}
	for rows.Next() {
		var inventory models.Inventory
		err := rows.Scan(&inventory.ID, &inventory.ProductID, &inventory.Quantity, &inventory.WarehouseLocation, &inventory.CreatedAt, &inventory.UpdatedAt)
		if err != nil {
			r.logger.Error("Failed to scan inventory", "error", err)
			return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to scan inventory data", err)
		}
		inventories = append(inventories, &inventory)
	}

	if err = rows.Err(); err != nil {
		r.logger.Error("Failed to iterate inventory rows", "error", err)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to iterate inventory rows", err)
	}

	return inventories, nil
}

// AdjustStock adjusts the stock quantity for a product (can be positive or negative)
func (r *InventoryPostgresRepository) AdjustStock(ctx context.Context, productID string, adjustment int) (*models.Inventory, error) {
	// First get current inventory
	currentInventory, err := r.GetInventoryByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}

	// Calculate new quantity
	newQuantity := currentInventory.Quantity + adjustment
	if newQuantity < 0 {
		return nil, utils.NewDomainError(utils.InvalidInputError, "Insufficient stock for adjustment", nil)
	}

	// Update with new quantity
	updateReq := &models.UpdateInventoryRequest{
		Quantity: &newQuantity,
	}

	return r.UpdateInventory(ctx, productID, updateReq)
}

// Close closes all prepared statements
func (r *InventoryPostgresRepository) Close() error {
	var errs []error

	if r.createInventoryStmt != nil {
		if err := r.createInventoryStmt.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close create inventory statement: %w", err))
		}
	}

	if r.getInventoryByProductStmt != nil {
		if err := r.getInventoryByProductStmt.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close get inventory by product statement: %w", err))
		}
	}

	if r.updateInventoryStmt != nil {
		if err := r.updateInventoryStmt.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close update inventory statement: %w", err))
		}
	}

	if r.deleteInventoryStmt != nil {
		if err := r.deleteInventoryStmt.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close delete inventory statement: %w", err))
		}
	}

	if r.getLowStockStmt != nil {
		if err := r.getLowStockStmt.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close get low stock statement: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing prepared statements: %v", errs)
	}

	return nil
}

func (r *InventoryPostgresRepository) GetDBClient() *sql.DB {
	return r.db
}

func (r *InventoryPostgresRepository) ListInventories(ctx context.Context, options models.PaginationOption[models.InventoryFilter]) (*models.Pagination[models.Inventory], error) {
	// Implementation for listing inventories with pagination and filtering
	whereParts := []string{}
	args := []interface{}{}
	argIndex := 1
	filter := options.Filter
	offset := options.Offset
	limit := options.Limit

	if filter != nil {
		if filter.Query != nil {
			whereParts = append(whereParts, fmt.Sprintf("(warehouse_location ILIKE $%d)", argIndex))
			args = append(args, "%"+*filter.Query+"%")
			argIndex += 1
		}
		if filter.ProductID != nil {
			whereParts = append(whereParts, fmt.Sprintf("product_id = $%d", argIndex))
			args = append(args, *filter.ProductID)
			argIndex += 1
		}
		if filter.MinQuantity != nil && filter.MaxQuantity != nil {
			whereParts = append(whereParts, fmt.Sprintf("quantity BETWEEN $%d AND $%d", argIndex, argIndex+1))
			args = append(args, *filter.MinQuantity, *filter.MaxQuantity)
			argIndex += 2
		} else if filter.MinQuantity != nil {
			whereParts = append(whereParts, fmt.Sprintf("quantity >= $%d", argIndex))
			args = append(args, *filter.MinQuantity)
			argIndex += 1
		} else if filter.MaxQuantity != nil {
			whereParts = append(whereParts, fmt.Sprintf("quantity <= $%d", argIndex))
			args = append(args, *filter.MaxQuantity)
			argIndex += 1
		}
		if filter.Warehouse != nil {
			whereParts = append(whereParts, fmt.Sprintf("warehouse_location = $%d", argIndex))
			args = append(args, *filter.Warehouse)
			argIndex += 1
		}

		if filter.Threshold != nil {
			whereParts = append(whereParts, fmt.Sprintf("quantity < $%d", argIndex))
			args = append(args, *filter.Threshold)
			argIndex += 1
		}
	}

	whereClause := strings.Join(whereParts, " AND ")

	sortBy := options.SortBy
	sortByClause := ""
	if sortBy != nil && len(*sortBy) > 0 {
		orderParts := []string{}
		for _, sort := range *sortBy {
			orderParts = append(orderParts, fmt.Sprintf("%s %s", sort.Field, strings.ToUpper(sort.Direction)))
		}
		sortByClause = " ORDER BY " + strings.Join(orderParts, ", ")
	} else {
		sortByClause = " ORDER BY created_at DESC"
	}

	// Count query should use the same WHERE clause and args as the main query
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM inventories%s", func() string {
		if whereClause != "" {
			return " WHERE " + whereClause
		}
		return ""
	}())

	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		r.logger.Error("Failed to count inventories", "error", err)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to count inventories", err)
	}

	query := fmt.Sprintf(`
        SELECT id, product_id, quantity, warehouse_location, created_at, updated_at
        FROM inventories
        %s
        %s
        LIMIT $%d OFFSET $%d
    `, func() string {
		if whereClause != "" {
			return "WHERE " + whereClause
		}
		return ""
	}(), sortByClause, argIndex, argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		r.logger.Error("Failed to list inventories", "error", err)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to fetch inventories", err)
	}
	defer rows.Close()

	inventories := []*models.Inventory{}
	for rows.Next() {
		var inventory models.Inventory
		err := rows.Scan(&inventory.ID, &inventory.ProductID, &inventory.Quantity, &inventory.WarehouseLocation, &inventory.CreatedAt, &inventory.UpdatedAt)
		if err != nil {
			r.logger.Error("Failed to scan inventory", "error", err)
			return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to scan inventory data", err)
		}
		inventories = append(inventories, &inventory)
	}

	if err = rows.Err(); err != nil {
		r.logger.Error("Failed to iterate inventory rows", "error", err)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to iterate inventory rows", err)
	}

	page := offset/limit + 1
	pageSize := limit
	totalPages := (total + limit - 1) / limit

	result := &models.Pagination[models.Inventory]{
		Data:       inventories,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}

	return result, nil
}
