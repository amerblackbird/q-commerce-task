package models

import "time"

var AllowedInventorySortFields = []string{"quantity", "created_at", "updated_at"}

// Dto for creating an inventory entry
type CreateInventoryRequest struct {
	ProductID         string  `json:"product_id" validate:"required,uuid"`
	Quantity          int     `json:"quantity" validate:"required,gte=0"`
	WarehouseLocation *string `json:"warehouse_location,omitempty" validate:"omitempty,min=1,max=255"`
}

// Dto for updating an inventory entry
type UpdateInventoryRequest struct {
	Quantity          *int    `json:"quantity,omitempty" validate:"omitempty,gte=0"`
	WarehouseLocation *string `json:"warehouse_location,omitempty" validate:"omitempty,min=1,max=255"`
}

// Dto for stock adjustment
type StockAdjustmentRequest struct {
	ProductID  string `json:"product_id" validate:"required,uuid"`
	Adjustment int    `json:"adjustment" validate:"required,ne=0"`
}

// Domain model for Inventory
type Inventory struct {
	ID                string    `json:"id"`
	ProductID         string    `json:"product_id"`
	Quantity          int       `json:"quantity"`
	WarehouseLocation *string   `json:"warehouse_location"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// Filter options for querying inventory
type InventoryFilter struct {
	Query       *string `json:"query,omitempty"`
	MinQuantity *int    `json:"min_quantity,omitempty"`
	MaxQuantity *int    `json:"max_quantity,omitempty"`
	Warehouse   *string `json:"warehouse,omitempty"`
	ProductID   *string `json:"product_id,omitempty"`
	Threshold   *int    `json:"threshold,omitempty"`
}

type StockAvailabilityItemRequest struct {
	ProductID        string `json:"product_id" validate:"required,uuid"`
	Quantity int    `json:"quantity" validate:"required,gt=0"`
}

type StockAvailabilityRequest struct {
	Items []StockAvailabilityItemRequest `json:"items" validate:"required,dive,required"`
}

type StockAvailabilityItemResponse struct {
	ProductID         string `json:"product_id"`
	RequestedQuantity int    `json:"requested_quantity"`
	AvailableStock    int    `json:"available_stock"`
	Status            string `json:"status"` // e.g., "available", "insufficient_stock", "out_of_stock"
}

type StockAvailabilityResponse struct {
	Available bool                            `json:"available"`
	Items     []StockAvailabilityItemResponse `json:"items"`
}
