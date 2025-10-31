package database

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"qcommerce-products-service/internal/logger"
	"qcommerce-products-service/internal/models"
	"qcommerce-products-service/internal/utils"
	"strings"
)

type ProductsPostgresRepository struct {
	db                    *sql.DB
	logger                logger.Logger
	createProductStmt     *sql.Stmt
	getProductByIdStmt    *sql.Stmt
	updateProductStmt     *sql.Stmt
	deleteProductStmt     *sql.Stmt
	bulkUpdateProductStmt *sql.Stmt
}

// NewProductsPostgresRepository creates a new ProductsPostgresRepository with prepared statements
func NewProductsPostgresRepository(db *sql.DB, logger logger.Logger) ProductsRepository {
	repo := &ProductsPostgresRepository{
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
func (r *ProductsPostgresRepository) initPreparedStatements() error {
	var err error

	// Create product statement
	r.createProductStmt, err = r.db.Prepare(`
		INSERT INTO products (name, description, price, category) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id, name, description, price, category, created_at, updated_at
	`)
	if err != nil {
		return utils.NewDomainError(
			utils.DatabaseConnectionError,
			"failed to prepare create product statement",
			err,
		)
	}

	// Get product by ID statement
	r.getProductByIdStmt, err = r.db.Prepare(`
		SELECT id, name, description, price, category, created_at, updated_at 
		FROM products 
		WHERE id = $1
	`)
	if err != nil {
		return utils.NewDomainError(
			utils.DatabaseConnectionError,
			"failed to prepare get product by ID statement",
			err,
		)
	}

	// Update product statement
	r.updateProductStmt, err = r.db.Prepare(`
		UPDATE products SET 
			name = COALESCE($1, name), 
			description = COALESCE($2, description), 
			price = COALESCE($3, price), 
			category = COALESCE($4, category),
			updated_at = NOW() 
		WHERE id = $5 
		RETURNING id, name, description, price, category, created_at, updated_at
	`)
	if err != nil {
		return utils.NewDomainError(
			utils.DatabaseConnectionError,
			"failed to prepare update product statement",
			err,
		)
	}

	// Delete product statement
	r.deleteProductStmt, err = r.db.Prepare(`DELETE FROM products WHERE id = $1`)
	if err != nil {
		return utils.NewDomainError(
			utils.DatabaseConnectionError,
			"failed to prepare delete product statement",
			err,
		)
	}

	// Bulk update product statement
	r.bulkUpdateProductStmt, err = r.db.Prepare(`
		UPDATE products SET 
			name = COALESCE($1, name), 
			description = COALESCE($2, description), 
			price = COALESCE($3, price), 
			category = COALESCE($4, category),
			updated_at = NOW() 
		WHERE id = $5
	`)
	if err != nil {
		return utils.NewDomainError(
			utils.DatabaseConnectionError,
			"failed to prepare bulk update product statement",
			err,
		)
	}

	return nil
}

// CreateProduct creates a new product in the database using prepared statement
func (r *ProductsPostgresRepository) CreateProduct(ctx context.Context, req *models.CreateProductRequest) (*models.Product, error) {
	row := r.createProductStmt.QueryRowContext(ctx, req.Name, req.Description, req.Price, req.Category)

	var product models.Product
	err := row.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Category, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		r.logger.Error("Failed to create product", "error", err)
		return nil, utils.NewDomainError(utils.UnableToCreateError, "Failed to create product", err)
	}
	return &product, nil
}

// GetProductById retrieves a product by its ID from the database using prepared statement
func (r *ProductsPostgresRepository) GetProductById(ctx context.Context, productId string) (*models.Product, error) {
	row := r.getProductByIdStmt.QueryRowContext(ctx, productId)

	var product models.Product
	err := row.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Category, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, utils.NewDomainErrorWithStatus(utils.ResourceNotFoundError, "Product not found", err, http.StatusNotFound)
		}
		r.logger.Error("Failed to get product", "error", err, "productId", productId)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to fetch product", err)
	}
	return &product, nil
}

// UpdateProduct updates an existing product in the database using prepared statement
func (r *ProductsPostgresRepository) UpdateProduct(ctx context.Context, productId string, req *models.UpdateProductRequest) (*models.Product, error) {
	row := r.updateProductStmt.QueryRowContext(ctx, req.Name, req.Description, req.Price, req.Category, productId)

	var product models.Product
	err := row.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Category, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, utils.NewDomainError(utils.ResourceNotFoundError, "Product not found for update", err)
		}
		r.logger.Error("Failed to update product", "error", err, "productId", productId)
		return nil, utils.NewDomainError(utils.UnableToUpdateError, "Failed to update product", err)
	}
	return &product, nil
}

// DeleteProduct deletes a product by its ID from the database using prepared statement
func (r *ProductsPostgresRepository) DeleteProduct(ctx context.Context, productId string) error {
	result, err := r.deleteProductStmt.ExecContext(ctx, productId)
	if err != nil {
		r.logger.Error("Failed to delete product", "error", err, "productId", productId)
		return utils.NewDomainError(utils.UnableToDeleteError, "Failed to delete product", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		r.logger.Error("Failed to get rows affected", "error", err)
		return utils.NewDomainError(utils.DatabaseConnectionError, "Database error occurred", err)
	}

	if rowsAffected == 0 {
		return utils.NewDomainError(utils.ResourceNotFoundError, "Product not found for deletion", sql.ErrNoRows)
	}

	return nil
}

// ListProducts lists products with pagination and filtering
func (r *ProductsPostgresRepository) ListProducts(ctx context.Context, options models.PaginationOption[models.ProductFilter]) (*models.Pagination[models.Product], error) {
	// Implementation for listing products with pagination and filtering
	whereParts := []string{}
	args := []interface{}{}
	argIndex := 1
	filter := options.Filter
	offset := options.Offset
	limit := options.Limit
	if filter != nil {
		if filter.Query != nil {
			whereParts = append(whereParts, fmt.Sprintf("(name ILIKE $%d OR description ILIKE $%d)", argIndex, argIndex+1))
			args = append(args, "%"+*filter.Query+"%", "%"+*filter.Query+"%")
			argIndex += 2
		}
		if filter.MinPrice != nil && filter.MaxPrice != nil {
			whereParts = append(whereParts, fmt.Sprintf("price BETWEEN $%d AND $%d", argIndex, argIndex+1))
			args = append(args, *filter.MinPrice, *filter.MaxPrice)
			argIndex += 2
		} else if filter.MinPrice != nil {
			whereParts = append(whereParts, fmt.Sprintf("price >= $%d", argIndex))
			args = append(args, *filter.MinPrice)
			argIndex += 1
		} else if filter.MaxPrice != nil {
			whereParts = append(whereParts, fmt.Sprintf("price <= $%d", argIndex))
			args = append(args, *filter.MaxPrice)
			argIndex += 1
		}
		if filter.Category != nil {
			whereParts = append(whereParts, fmt.Sprintf("category = $%d", argIndex))
			args = append(args, *filter.Category)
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
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM products%s", func() string {
		if whereClause != "" {
			return " WHERE " + whereClause
		}
		return ""
	}())

	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		r.logger.Error("Failed to count products", "error", err)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to count products", err)
	}

	query := fmt.Sprintf(`
		SELECT id, name, description, price, category, created_at, updated_at
		FROM products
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
		r.logger.Error("Failed to list products", "error", err)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to fetch products", err)
	}
	defer rows.Close()

	products := []*models.Product{}
	for rows.Next() {
		var product models.Product
		err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Category, &product.CreatedAt, &product.UpdatedAt)
		if err != nil {
			r.logger.Error("Failed to scan product", "error", err)
			return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to scan product data", err)
		}
		products = append(products, &product)
	}

	if err = rows.Err(); err != nil {
		r.logger.Error("Failed to iterate vehicle brand rows", "error", err)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to iterate product rows", err)
	}

	page := offset/limit + 1
	pageSize := limit
	totalPages := (total + limit - 1) / limit

	result := &models.Pagination[models.Product]{
		Data:       products,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}

	return result, nil
}

func (r *ProductsPostgresRepository) SearchProducts(ctx context.Context, options models.ProductFilter) ([]*models.Product, error) {
	// Implementation for listing products with pagination and filtering
	whereParts := []string{}
	args := []interface{}{}
	argIndex := 1
	if options.Query != nil {
		whereParts = append(whereParts, fmt.Sprintf("(name ILIKE $%d OR description ILIKE $%d)", argIndex, argIndex+1))
		args = append(args, "%"+*options.Query+"%", "%"+*options.Query+"%")
		argIndex += 2
	}

	if options.MinPrice != nil && options.MaxPrice != nil {
		whereParts = append(whereParts, fmt.Sprintf("price BETWEEN $%d AND $%d", argIndex, argIndex+1))
		args = append(args, *options.MinPrice, *options.MaxPrice)
		argIndex += 2
	} else if options.MinPrice != nil {
		whereParts = append(whereParts, fmt.Sprintf("price >= $%d", argIndex))
		args = append(args, *options.MinPrice)
		argIndex += 1
	} else if options.MaxPrice != nil {
		whereParts = append(whereParts, fmt.Sprintf("price <= $%d", argIndex))
		args = append(args, *options.MaxPrice)
		argIndex += 1
	}
	if options.Category != nil {
		whereParts = append(whereParts, fmt.Sprintf("category = $%d", argIndex))
		args = append(args, *options.Category)
		argIndex += 1
	}

	whereClause := strings.Join(whereParts, " AND ")

	// Count query should use the same WHERE clause and args as the main query
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM products%s", func() string {
		if whereClause != "" {
			return " WHERE " + whereClause
		}
		return ""
	}())

	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		r.logger.Error("Failed to count products", "error", err)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to count products for search", err)
	}

	query := fmt.Sprintf(`
		SELECT id, name, description, price, category, created_at, updated_at
		FROM products
		%s
		ORDER BY created_at DESC
		LIMIT $%d
	`, func() string {
		if whereClause != "" {
			return "WHERE " + whereClause
		}
		return ""
	}(), argIndex)

	args = append(args, 5)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		r.logger.Error("Failed to list products", "error", err)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to search products", err)
	}
	defer rows.Close()

	products := []*models.Product{}
	for rows.Next() {
		var product models.Product
		err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Category, &product.CreatedAt, &product.UpdatedAt)
		if err != nil {
			r.logger.Error("Failed to scan product", "error", err)
			return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to scan search product data", err)
		}
		products = append(products, &product)
	}

	if err = rows.Err(); err != nil {
		r.logger.Error("Failed to iterate vehicle brand rows", "error", err)
		return nil, utils.NewDomainError(utils.UnableToFetchError, "Failed to iterate search product rows", err)
	}
	return products, nil
}

func (r *ProductsPostgresRepository) BulkUpdateProducts(ctx context.Context, req *models.BulkUpdateProductRequest) error {
	// Implementation for bulk updating products using prepared statement
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		r.logger.Error("Failed to begin transaction", "error", err)
		return utils.NewDomainError(utils.DatabaseConnectionError, "Failed to begin transaction", err)
	}

	// Prepare statement within transaction for bulk updates
	stmt := tx.StmtContext(ctx, r.bulkUpdateProductStmt)
	defer stmt.Close()

	for _, item := range req.Products {
		_, err := stmt.ExecContext(ctx, item.Name, item.Description, item.Price, item.Category, item.ID)
		if err != nil {
			tx.Rollback()
			r.logger.Error("Failed to update product in bulk", "error", err, "productId", item.ID)
			return utils.NewDomainError(utils.UnableToUpdateError, "Failed to bulk update products", err)
		}
	}

	err = tx.Commit()
	if err != nil {
		r.logger.Error("Failed to commit transaction", "error", err)
		return utils.NewDomainError(utils.DatabaseConnectionError, "Failed to commit bulk update transaction", err)
	}
	return nil
}

// Close closes all prepared statements
func (r *ProductsPostgresRepository) Close() error {
	var errs []error

	if r.createProductStmt != nil {
		if err := r.createProductStmt.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close create product statement: %w", err))
		}
	}

	if r.getProductByIdStmt != nil {
		if err := r.getProductByIdStmt.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close get product by ID statement: %w", err))
		}
	}

	if r.updateProductStmt != nil {
		if err := r.updateProductStmt.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close update product statement: %w", err))
		}
	}

	if r.deleteProductStmt != nil {
		if err := r.deleteProductStmt.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close delete product statement: %w", err))
		}
	}

	if r.bulkUpdateProductStmt != nil {
		if err := r.bulkUpdateProductStmt.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close bulk update product statement: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing prepared statements: %v", errs)
	}

	return nil
}

func (r *ProductsPostgresRepository) GetDBClient() *sql.DB {
	return r.db
}
