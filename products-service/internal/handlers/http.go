package handlers

import (
	"encoding/json"
	"net/http"
	config "qcommerce-products-service/configs"
	"qcommerce-products-service/internal/database"
	"qcommerce-products-service/internal/logger"
	"qcommerce-products-service/internal/models"
	"qcommerce-products-service/internal/utils"
	"regexp"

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

	// Get product
	GetProductById(w http.ResponseWriter, r *http.Request)

	// Get products
	GetProducts(w http.ResponseWriter, r *http.Request)

	// Create product
	CreateProduct(w http.ResponseWriter, r *http.Request)

	// Update product
	UpdateProduct(w http.ResponseWriter, r *http.Request)

	// Delete product
	DeleteProduct(w http.ResponseWriter, r *http.Request)

	// Search products
	SearchProducts(w http.ResponseWriter, r *http.Request)

	// Bulk update products
	BulkUpdateProducts(w http.ResponseWriter, r *http.Request)
}

type BaseHTTPHandler struct {
	productsService database.ProductsService
	config          config.ServerConfig
	logger          logger.Logger
	validator       validator.Validate
}

// Create a new type that implements the HTTPHandler interface
func NewBaseHTTPHandler(
	productsService database.ProductsService,
	config config.ServerConfig,
	logger logger.Logger,
) HTTPHandler {
	return &BaseHTTPHandler{
		productsService: productsService,
		config:          config,
		logger:          logger,
		validator:       *utils.NewValidator(),
	}
}

func (h *BaseHTTPHandler) SetupRoutes(r *mux.Router) {
	// add API prefix from config
	apiPrefix := h.config.ApiPrefix
	r = r.PathPrefix(apiPrefix).Subrouter()

	// Health check endpoint
	r.HandleFunc("/health", h.HealthCheck).Methods("GET")

	// Product endpoints

	r.HandleFunc("/products/search", h.SearchProducts).Methods("GET")
	r.HandleFunc("/products/bulk-update", h.BulkUpdateProducts).Methods("POST")

	r.HandleFunc("/products/{id}", h.GetProductById).Methods("GET")
	r.HandleFunc("/products", h.GetProducts).Methods("GET")
	r.HandleFunc("/products", h.CreateProduct).Methods("POST")
	r.HandleFunc("/products/{id}", h.UpdateProduct).Methods("PUT")
	r.HandleFunc("/products/{id}", h.DeleteProduct).Methods("DELETE")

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
				zap.String("service", "qcommerce-products-service"))
		} else {
			h.logger.Info("Registered HTTP route",
				zap.String("route", route),
				zap.String("service", "qcommerce-products-service"))
		}
	}
	return nil
}

func (h *BaseHTTPHandler) GetProductById(w http.ResponseWriter, r *http.Request) {
	// Implementation goes here
	id := mux.Vars(r)["id"]
	if id == "" {
		h.ResponseWithResouseNotFound(w, "id")
		return
	}

	h.logger.Info("Fetching product", zap.String("product_id", id))

	// Valudate UUID format
	if !utils.ValidateUUID(id) {
		h.ResponseWithCustomError(w, http.StatusBadRequest, *utils.NewDomainError(
			utils.InvalidInputError,
			"Invalid product ID format", nil))
		return
	}

	product, err := h.productsService.GetProductById(r.Context(), id)

	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	h.ResponseWithJSON(w, http.StatusOK, product)
}

func (h *BaseHTTPHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	limit, offset, sortBy, err := h.getPaginationParams(r, models.AllowedProductSortFields)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	filter, err := h.getProductFilterParams(r)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	options := *models.NewPaginationOption(limit, offset, sortBy, filter)

	products, err := h.productsService.ListProducts(r.Context(), options)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	h.ResponseWithJSON(w, http.StatusOK, products)

}

func (h *BaseHTTPHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	// Implementation goes here
	var req models.CreateProductRequest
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

	product, err := h.productsService.CreateProduct(r.Context(), &req)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	h.ResponseWithJSON(w, http.StatusCreated, product)

}

func (h *BaseHTTPHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if id == "" {
		h.ResponseWithResouseNotFound(w, "id")
		return
	}
	// Valudate UUID format
	if !utils.ValidateUUID(id) {
		h.ResponseWithCustomError(w, http.StatusBadRequest, *utils.NewDomainError(
			utils.InvalidInputError,
			"Invalid product ID format", nil))
		return
	}

	var req models.UpdateProductRequest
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

	product, err := h.productsService.UpdateProduct(r.Context(), id, &req)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	h.ResponseWithJSON(w, http.StatusOK, product)
}

func (h *BaseHTTPHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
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
			"Invalid product ID format", nil))
		return
	}

	h.logger.Info("Deleting product", zap.String("product_id", id))

	err := h.productsService.DeleteProduct(r.Context(), id)
	if err != nil {
		h.logger.Error("Failed to delete product", zap.String("product_id", id), zap.Error(err))
		h.ResponseWithError(w, err)
		return
	}

	h.logger.Info("Product deleted successfully", zap.String("product_id", id))

	h.ResponseWithJSON(w, http.StatusNoContent, nil)
}

func (h *BaseHTTPHandler) SearchProducts(w http.ResponseWriter, r *http.Request) {
	limit, offset, sortBy, err := h.getPaginationParams(r, models.AllowedProductSortFields)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	filter, err := h.getProductFilterParams(r)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	options := *models.NewPaginationOption(limit, offset, sortBy, filter)

	products, err := h.productsService.ListProducts(r.Context(), options)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	h.ResponseWithJSON(w, http.StatusOK, products)
}

func (h *BaseHTTPHandler) BulkUpdateProducts(w http.ResponseWriter, r *http.Request) {
	// Implementation goes here
	var req models.BulkUpdateProductRequest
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

	result, err := h.productsService.BulkUpdateProducts(r.Context(), &req)
	if err != nil {
		h.ResponseWithError(w, err)
		return
	}

	h.ResponseWithJSON(w, http.StatusOK, result)
}

func (h *BaseHTTPHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	result := h.productsService.HealthCheck(r.Context())

	response := map[string]string{
		"service":  "products-service",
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
	w.Write([]byte(`{"error":"Resource not found", "service":"products-service","version":"1.0.0"}`))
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

func (h *BaseHTTPHandler) getProductFilterParams(r *http.Request) (*models.ProductFilter, error) {
	filter := models.ProductFilter{}
	if query := r.URL.Query().Get("query"); query != "" {
		filter.Query = &query
	}

	if minPriceStr := r.URL.Query().Get("min_price"); minPriceStr != "" {
		minPrice, err := strconv.ParseFloat(minPriceStr, 64)
		if err != nil {
			return nil, utils.NewDomainError(
				utils.InvalidInputError,
				"Invalid min_price format", nil)
		}
		filter.MinPrice = &minPrice
	}
	if maxPriceStr := r.URL.Query().Get("max_price"); maxPriceStr != "" {
		maxPrice, err := strconv.ParseFloat(maxPriceStr, 64)
		if err != nil {
			return nil, utils.NewDomainError(
				utils.InvalidInputError,
				"Invalid max_price format", nil)
		}
		filter.MaxPrice = &maxPrice
	}

	if category := r.URL.Query().Get("category"); category != "" {
		filter.Category = &category
	}

	return &filter, nil
}
