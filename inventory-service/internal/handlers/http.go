package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	config "qcommerce-inventory-service/configs"
	"qcommerce-inventory-service/internal/database"
	"qcommerce-inventory-service/internal/logger"
	"qcommerce-inventory-service/internal/models"
	"qcommerce-inventory-service/internal/utils"
	"regexp"
	"time"

	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

type HTTPHandler interface {
	// SetupRoutes sets up the HTTP routes for the handler
	SetupRoutes(router *mux.Router)

	// Show all registered routes
	ShowRoutes(r *mux.Router) error

	// Health check
	HealthCheck(w http.ResponseWriter, r *http.Request)

	// Not found
	NotFound(w http.ResponseWriter, r *http.Request)

	// Get Inventory
	GetInventoryById(w http.ResponseWriter, r *http.Request)

	// Create Inventory
	CreateInventory(w http.ResponseWriter, r *http.Request)

	// Update Inventory
	UpdateInventory(w http.ResponseWriter, r *http.Request)

	// Delete Inventory
	DeleteInventory(w http.ResponseWriter, r *http.Request)

	// Get low stock items
	GetLowStockItems(w http.ResponseWriter, r *http.Request)

	// Check stock availability
	CheckStockAvailability(w http.ResponseWriter, r *http.Request)
}

type BaseHTTPHandler struct {
	inventoryService database.InventoryService
	config           config.ServerConfig
	logger           logger.Logger
	validator        validator.Validate
}

// Create a new type that implements the HTTPHandler interface
func NewBaseHTTPHandler(
	inventoryService database.InventoryService,
	config config.ServerConfig,
	logger logger.Logger,
) HTTPHandler {
	return &BaseHTTPHandler{
		inventoryService: inventoryService,
		config:           config,
		logger:           logger,
		validator:        *utils.NewValidator(),
	}
}

func (h *BaseHTTPHandler) SetupRoutes(r *mux.Router) {
	// add API prefix from config
	apiPrefix := h.config.ApiPrefix
	r = r.PathPrefix(apiPrefix).Subrouter()

	// Health check endpoint
	r.HandleFunc("/health", h.HealthCheck).Methods("GET")

	// Inventory endpoints
	r.HandleFunc("/inventory/low-stock", h.GetLowStockItems).Methods("GET")
	r.HandleFunc("/inventory/check-availability", h.CheckStockAvailability).Methods("GET")
	r.HandleFunc("/inventory/{id}", h.GetInventoryById).Methods("GET")
	r.HandleFunc("/inventory", h.GetInventorys).Methods("GET")
	r.HandleFunc("/inventory", h.CreateInventory).Methods("POST")
	r.HandleFunc("/inventory/{id}", h.UpdateInventory).Methods("PUT")
	r.HandleFunc("/inventory/{id}", h.DeleteInventory).Methods("DELETE")

	// 404 Handler
	r.NotFoundHandler = http.HandlerFunc(h.NotFound)

	// Log all routes
	if err := h.ShowRoutes(r); err != nil {
		h.logger.Error("Failed to show routes", zap.Error(err))
	}
}

func (h *BaseHTTPHandler) ShowRoutes(r *mux.Router) error {

	var routes []string
	err := r.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		pathTemplate, err := route.GetPathTemplate()
		if err != nil {
			return err
		}
		methods, err := route.GetMethods()
		if err != nil {
			// If no methods are defined, skip this route or use a default
			routes = append(routes, "ALL "+pathTemplate)
			return nil
		}

		routes = append(routes, strings.Join(methods, ",")+" "+pathTemplate)
		return nil
	})
	if err != nil {
		return err
	}

	for _, route := range routes {
		parts := strings.SplitN(route, " ", 2)
		if len(parts) == 2 {
			h.logger.Info("Registered HTTP route",
				zap.String("methods", parts[0]),
				zap.String("path", parts[1]),
				zap.String("service", "qcommerce-inventory-service"))
		} else {
			h.logger.Info("Registered HTTP route",
				zap.String("route", route),
				zap.String("service", "qcommerce-inventory-service"))
		}
	}
	return nil
}

func (h *BaseHTTPHandler) GetInventoryById(w http.ResponseWriter, r *http.Request) {
	// Implementation goes here
	id := mux.Vars(r)["id"]
	if id == "" {
		h.ResponseWithResouseNotFound(w, "id")
		return
	}

	h.logger.Info("Fetching Inventory", zap.String("Inventory_id", id))

	// Valudate UUID format
	if !utils.ValidateUUID(id) {
		h.ResponseWithCustomError(w, http.StatusBadRequest, *utils.NewDomainError(
			utils.InvalidInputError,
			"Invalid Inventory ID format", nil))
		return
	}

	Inventory, err := h.inventoryService.GetInventoryById(r.Context(), id)

	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	h.ResponseWithJSON(w, http.StatusOK, Inventory)
}

func (h *BaseHTTPHandler) GetInventorys(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("Listing Inventorys")

	limit, offset, sortBy, err := h.getPaginationParams(r, models.AllowedInventorySortFields)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	filter, err := h.getInventoryFilterParams(r)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	options := *models.NewPaginationOption(limit, offset, sortBy, filter)

	Inventorys, err := h.inventoryService.ListInventories(r.Context(), options)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	h.ResponseWithJSON(w, http.StatusOK, Inventorys)

}

func (h *BaseHTTPHandler) CreateInventory(w http.ResponseWriter, r *http.Request) {
	// Implementation goes here
	var req models.CreateInventoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Log the error

		// Return a 400 Bad Request error
		h.ResponseWithError(w, err)
		return
	}

	// Validate the request body
	if err := h.validator.Struct(req); err != nil {
		// Return a 400 Bad Request error with validation errors
		errors := utils.GetValidationErrors(err.(validator.ValidationErrors))

		// Log the validation errors
		h.ResponseWithValidationError(w, http.StatusBadRequest, errors)
		return
	}

	Inventory, err := h.inventoryService.CreateInventory(r.Context(), &req)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	h.ResponseWithJSON(w, http.StatusCreated, Inventory)

}

func (h *BaseHTTPHandler) UpdateInventory(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if id == "" {
		h.ResponseWithResouseNotFound(w, "id")
		return
	}
	// Valudate UUID format
	if !utils.ValidateUUID(id) {
		h.ResponseWithCustomError(w, http.StatusBadRequest, *utils.NewDomainError(
			utils.InvalidInputError,
			"Invalid Inventory ID format", nil))
		return
	}

	var req models.UpdateInventoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Log the error

		// Return a 400 Bad Request error
		h.ResponseWithError(w, err)
		return
	}

	// Validate the request body
	if err := h.validator.Struct(req); err != nil {
		// Return a 400 Bad Request error with validation errors
		errors := utils.GetValidationErrors(err.(validator.ValidationErrors))

		// Log the validation errors
		h.ResponseWithValidationError(w, http.StatusBadRequest, errors)
		return
	}

	Inventory, err := h.inventoryService.UpdateInventory(r.Context(), id, &req)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	h.ResponseWithJSON(w, http.StatusOK, Inventory)
}

func (h *BaseHTTPHandler) DeleteInventory(w http.ResponseWriter, r *http.Request) {
	// Implementation goes here
	// Implementation goes here
	id := mux.Vars(r)["id"]
	if id == "" {
		h.ResponseWithResouseNotFound(w, "id")
		return
	}

	// Valudate UUID format
	if !utils.ValidateUUID(id) {
		h.ResponseWithCustomError(w, http.StatusBadRequest, *utils.NewDomainError(
			utils.InvalidInputError,
			"Invalid Inventory ID format", nil))
		return
	}

	h.logger.Info("Deleting Inventory", zap.String("Inventory_id", id))

	err := h.inventoryService.DeleteInventory(r.Context(), id)
	if err != nil {
		h.logger.Error("Failed to delete Inventory", zap.String("Inventory_id", id), zap.Error(err))
		h.ResponseWithError(w, err)
		return
	}

	h.logger.Info("Inventory deleted successfully", zap.String("Inventory_id", id))

	h.ResponseWithJSON(w, http.StatusNoContent, nil)
}

func (h *BaseHTTPHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	result := h.inventoryService.HealthCheck(r.Context())

	response := map[string]string{
		"service":  "Inventorys-service",
		"version":  "1.0.0",
		"status":   result["status"],
		"database": result["database"],
		"redis":    result["redis"],
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)

}

func (h *BaseHTTPHandler) NotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte(`{"error":"Resource not found", "service":"Inventorys-service","version":"1.0.0"}`))
}

// Helper methods for response handling
func (h *BaseHTTPHandler) getPaginationParams(r *http.Request, fields []string) (limit, offset int, sortBy *[]models.SortBy, err error) {
	limit = 20 // default
	offset = 0 // default

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err = strconv.Atoi(limitStr); err != nil {
			return 0, 0, nil, err
		}
		if limit > 100 {
			limit = 100 // max limit
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err = strconv.Atoi(offsetStr); err != nil {
			return 0, 0, nil, err
		}
	}

	value := r.URL.Query().Get("sort_by")
	if value == "" {
		return limit, offset, nil, nil
	}
	parts := regexp.MustCompile(",").Split(value, -1)
	var sortByList []models.SortBy
	for _, part := range parts {
		subParts := regexp.MustCompile(`\+`).Split(part, -1)
		field := subParts[0]
		// Only allow sorting by specific fields
		if !utils.StringInSlice(field, fields) {
			continue
		}
		direction := "asc" // Default direction
		if len(subParts) > 1 && (subParts[1] == "asc" || subParts[1] == "desc") {
			direction = subParts[1]
		}
		sortByList = append(sortByList, models.SortBy{
			Field:     field,
			Direction: direction,
		})
	}

	return limit, offset, &sortByList, nil
}

func (h *BaseHTTPHandler) GetLowStockItems(w http.ResponseWriter, r *http.Request) {
	threshold := 10 // default threshold
	if thresholdStr := r.URL.Query().Get("threshold"); thresholdStr != "" {
		if t, err := strconv.Atoi(thresholdStr); err == nil {
			threshold = t
		} else {
			h.ResponseWithCustomError(w, http.StatusBadRequest, *utils.NewDomainError(
				utils.InvalidInputError,
				"Invalid threshold format", nil))
			return
		}
	}

	limit, offset, sortBy, err := h.getPaginationParams(r, models.AllowedInventorySortFields)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	filter, err := h.getInventoryFilterParams(r)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}
	filter.Threshold = &threshold

	options := *models.NewPaginationOption(limit, offset, sortBy, filter)

	items, err := h.inventoryService.ListInventories(r.Context(), options)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	h.ResponseWithJSON(w, http.StatusOK, items)
}

func (h *BaseHTTPHandler) CheckStockAvailability(w http.ResponseWriter, r *http.Request) {
	var req models.StockAvailabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Log the error

		// Return a 400 Bad Request error
		h.ResponseWithError(w, err)
		return
	}

	// Validate the request body
	if err := h.validator.Struct(req); err != nil {
		// Return a 400 Bad Request error with validation errors
		errors := utils.GetValidationErrors(err.(validator.ValidationErrors))

		// Log the validation errors
		h.ResponseWithValidationError(w, http.StatusBadRequest, errors)
		return
	}

	response, err := h.inventoryService.CheckStockAvailability(r.Context(), &req)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	h.ResponseWithJSON(w, http.StatusOK, response)
}

func (h *BaseHTTPHandler) getInventoryFilterParams(r *http.Request) (*models.InventoryFilter, error) {
	filter := models.InventoryFilter{}

	if query := r.URL.Query().Get("query"); query != "" {
		filter.Query = &query
	}

	if warehouse := r.URL.Query().Get("warehouse"); warehouse != "" {
		filter.Warehouse = &warehouse
	}
	if productID := r.URL.Query().Get("product_id"); productID != "" {
		filter.ProductID = &productID
	}

	if minQuantityStr := r.URL.Query().Get("min_quantity"); minQuantityStr != "" {
		minQuantity, err := strconv.ParseInt(minQuantityStr, 10, 64)
		if err != nil {
			return nil, utils.NewDomainError(
				utils.InvalidInputError,
				"Invalid min quantity format", nil)
		}
		minQty := int(minQuantity)
		filter.MinQuantity = &minQty
	}
	if maxQuantityStr := r.URL.Query().Get("max_quantity"); maxQuantityStr != "" {
		maxQuantity, err := strconv.ParseInt(maxQuantityStr, 10, 64)
		if err != nil {
			return nil, utils.NewDomainError(
				utils.InvalidInputError,
				"Invalid max_quantity format", nil)
		}
		maxQty := int(maxQuantity)
		filter.MaxQuantity = &maxQty
	}

	return &filter, nil
}

// withTimeout wraps a handler function with timeout context
func (h *BaseHTTPHandler) withTimeout(timeout time.Duration, fn func(context.Context) (interface{}, error)) (interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	type result struct {
		data interface{}
		err  error
	}

	ch := make(chan result, 1)
	go func() {
		data, err := fn(ctx)
		ch <- result{data, err}
	}()

	select {
	case res := <-ch:
		return res.data, res.err
	case <-ctx.Done():
		return nil, utils.NewDomainError(utils.UserErrorServiceUnavailable, "Request timeout exceeded", ctx.Err())
	}
}

// Example of using timeout in a handler method
func (h *BaseHTTPHandler) GetInventoryByIdWithTimeout(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if id == "" {
		h.ResponseWithResouseNotFound(w, "id")
		return
	}

	h.logger.Info("Fetching Inventory with timeout", zap.String("Inventory_id", id))

	// Validate UUID format
	if !utils.ValidateUUID(id) {
		h.ResponseWithCustomError(w, http.StatusBadRequest, *utils.NewDomainError(
			utils.InvalidInputError,
			"Invalid Inventory ID format", nil))
		return
	}

	// Use timeout wrapper
	data, err := h.withTimeout(5*time.Second, func(ctx context.Context) (interface{}, error) {
		return h.inventoryService.GetInventoryById(ctx, id)
	})

	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	inventory := data.(*models.Inventory)
	h.ResponseWithJSON(w, http.StatusOK, inventory)
}
