package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	config "qcommerce-inventory-service/configs"
	"qcommerce-inventory-service/internal/cache"
	"qcommerce-inventory-service/internal/clients"
	database "qcommerce-inventory-service/internal/database"
	httpHandler "qcommerce-inventory-service/internal/handlers"
	"qcommerce-inventory-service/internal/middleware"

	"qcommerce-inventory-service/internal/logger"

	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	appLogger, err := logger.NewProductionZapLogger()
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}

	// Initialize database connection
	db, err := database.InitDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Close db connection on exit
	defer func() {
		if err := db.Close(); err != nil {
			appLogger.Error("Failed to close database connection", "error", err)
		} else {
			appLogger.Info("Database connection closed")
		}
	}()

	// Cache service initialization
	cacheClient := cache.NewRedisClient(cfg.Redis)

	cacheService := cache.NewRedisCacheService(cacheClient, cfg.Cache, appLogger)

	defer func() {
		if err := cacheService.Close(); err != nil {
			appLogger.Error("Failed to close Redis client", "error", err)
		} else {
			appLogger.Info("Redis client closed")
		}
	}()

	// Initialize repositories and services
	inventoriesRepo := database.NewInventoryPostgresRepository(db, appLogger)
	productsRepo := clients.NewProductsClient(cfg.Service.ProductsServiceURL,
		cfg.Service.RequestTimeout,
		appLogger)

	inventoriesService := database.NewInventoryPostgresService(inventoriesRepo, productsRepo, cacheService, appLogger)

	// Initialize HTTP handler
	httpHandlerInstance := httpHandler.NewBaseHTTPHandler(inventoriesService, cfg.Server, appLogger)

	// Setup routes
	r := mux.NewRouter()

	// Apply timeout middleware (5 seconds timeout)
	r.Use(middleware.TimeoutMiddleware(time.Duration(cfg.Service.RequestTimeout) * time.Millisecond))

	httpHandlerInstance.SetupRoutes(r)

	// Create HTTP server with timeouts
	httpAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	httpServer := &http.Server{
		Addr:         httpAddr,
		Handler:      r,
		ReadTimeout:  10 * time.Second, // Time to read request
		WriteTimeout: 10 * time.Second, // Time to write response
		IdleTimeout:  60 * time.Second, // Keep-alive timeout
	}

	// Start HTTP server in a goroutine
	go func() {
		appLogger.Info("HTTP Server starting", "address", httpAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Server shutting down...")

	// Close database repository
	if err := inventoriesRepo.Close(); err != nil {
		appLogger.Error("Failed to close database repository", "error", err)
	} else {
		appLogger.Info("Database repository closed")
	}
	if err := db.Close(); err != nil {
		appLogger.Error("Failed to close database connection", "error", err)
	}

	// Create a deadline to wait for shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown HTTP server
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("HTTP Server forced to shutdown: %v", err)
	}

	appLogger.Info("Servers exited")
}
