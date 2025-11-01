package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"qcommerce-inventory-service/internal/logger"
	"qcommerce-inventory-service/internal/models"
	"qcommerce-inventory-service/internal/utils"
	"strings"
)

type ProductsRepository interface {
	GetProduct(ctx context.Context, productID string) (*models.Product, error)
}

type ProductsClient struct {
	logger         logger.Logger
	baseURL        string
	httpClient     *http.Client
}

func NewProductsClient(baseURL string,
	requestTimeout int,
	logger logger.Logger) ProductsRepository {
	return &ProductsClient{
		baseURL:        baseURL,
		httpClient:     &http.Client{},
		logger:         logger,
	}
}

func (c *ProductsClient) GetProduct(ctx context.Context, productID string) (*models.Product, error) {
	// Make HTTP GET request to Products Service
	// URL: http://products-service:8080/api/products/:id
	url := fmt.Sprintf("%s/api/products/%s", c.baseURL, productID)
	c.logger.Info("Fetching product from URL:", "url", url)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		c.logger.Error("Failed to fetch product:", err)
		// Check if it's a DNS lookup error (no such host)
		if strings.Contains(err.Error(), "no such host") {
			return nil, utils.NewDomainErrorWithStatus(
				utils.ServiceUnavailableError,
				"products service unavailable",
				err,
				http.StatusServiceUnavailable,
			)
		}

		// Check for other types of errors as needed
		if strings.Contains(err.Error(), "timeout") {
			return nil, utils.NewDomainErrorWithStatus(
				utils.ServiceUnavailableError,
				"products service timeout",
				err,
				http.StatusGatewayTimeout,
			)
		}
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.logger.Error("Products service returned non-200 status:", "status", resp.Status)
		if resp.StatusCode == http.StatusNotFound {
			return nil, utils.NewDomainErrorWithStatus(
				utils.ResourceNotFoundError,
				"product not found",
				nil,
				http.StatusNotFound,
			)
		}
		if resp.StatusCode >= 500 {
			return nil, utils.NewDomainErrorWithStatus(
				utils.ServiceUnavailableError,
				"products service unavailable",
				nil,
				http.StatusInternalServerError,
			)
		}
		return nil, utils.NewDomainError(
			utils.UserErrorBadRequest,
			"failed to fetch product",
			nil,
		)
	}

	// Parse response and return Product model
	var product *models.Product
	if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
		c.logger.Error("Failed to decode product response:", err)
		return nil, err
	}

	return product, nil
}
