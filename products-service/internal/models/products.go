package models

import "time"

var AllowedProductSortFields = []string{"name", "price", "created_at", "updated_at"}

// Dto for creating a product
type CreateProductRequest struct {
	Name        string  `json:"name" validate:"required,min=2,max=255"`
	Description string  `json:"description" validate:"required,min=3,max=1000"`
	Price       float64 `json:"price" validate:"required,gt=0,lt=1000000"`
	Category    string  `json:"category" validate:"required,min=2,max=100"`
}

// Dto for updating a product
type UpdateProductRequest struct {
	Name        *string  `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description *string  `json:"description,omitempty" validate:"omitempty,min=1,max=1000"`
	Price       *float64 `json:"price,omitempty" validate:"omitempty,gt=0,lt=1000000"`
	Category    *string  `json:"category,omitempty" validate:"omitempty,min=2,max=100"`
}

type BulkUpdateProductItemRequest struct {
	ID string `json:"id" validate:"required,uuid"`
	UpdateProductRequest
}

type BulkUpdateProductRequest struct {
	Products []BulkUpdateProductItemRequest `json:"products" validate:"required,dive,required"`
}

type BulkUpdateProductResponse struct {
	Total    int `json:"total"`
	Succeded int `json:"succeeded"`
	Failed   int `json:"failed"`
}

// Domain model for Product
type Product struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Category    *string   `json:"category"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Filter options for querying products
type ProductFilter struct {
	MinPrice *float64 `json:"min_price,omitempty"`
	MaxPrice *float64 `json:"max_price,omitempty"`
	Query    *string  `json:"query,omitempty"`
	Category *string  `json:"category,omitempty"`
}
