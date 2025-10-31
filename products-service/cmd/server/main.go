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

	config "qcommerce-products-service/configs"
	"qcommerce-products-service/internal/cache"
	database "qcommerce-products-service/internal/database"
	httpHandler "qcommerce-products-service/internal/handlers"
	"qcommerce-products-service/internal/middleware"

	"qcommerce-products-service/internal/logger"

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

	productsRepo := database.NewProductsPostgresRepository(db, appLogger)
	productsService := database.NewProductsPostgresServices(productsRepo, cacheService, appLogger)

	// Initialize HTTP handler
	httpHandlerInstance := httpHandler.NewBaseHTTPHandler(productsService, cfg.Server, appLogger)

	// Setup routes
	r := mux.NewRouter()
	// Apply timeout middleware (5 seconds timeout)
	r.Use(middleware.TimeoutMiddleware(5 * time.Second))

	httpHandlerInstance.SetupRoutes(r)

	// Create HTTP server
	httpAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	httpServer := &http.Server{
		Addr:    httpAddr,
		Handler: r,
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

	// Close prepare statements repository
	if err := productsRepo.Close(); err != nil {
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
