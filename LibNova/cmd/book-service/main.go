package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"lms/config"
	"lms/database"
	"lms/services/book/controller"
	graphql "lms/services/book/graphql"
	"lms/services/book/model"
	"lms/services/book/repository"
	"lms/services/book/routes"
	"lms/services/book/service"
	"lms/shared/discovery"
	"lms/shared/logger"
	"lms/shared/middleware"

	_ "lms/services/book/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	if err := run(); err != nil {
		log.Fatal("Book Service failed: ", err)
	}
}

func run() error {
	// Load application configuration.
	appConfig, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize structured logging.
	appLogger, closeLogger, err := logger.New(
		"book-service",
		"logs/book-service.log",
	)
	if err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}
	defer closeLogger()

	// Connect to the Book database.
	db, err := database.Connect(appConfig.BookDB)
	if err != nil {
		return fmt.Errorf("failed to connect to Book database: %w", err)
	}
	defer func() {
		if err := database.Close(db); err != nil {
			appLogger.Error("Failed to close Book database", "error", err)
		}
	}()

	// Create the Book table if it does not exist.
	if err := db.AutoMigrate(&model.Book{}); err != nil {
		return fmt.Errorf("failed to migrate Book database: %w", err)
	}

	// Initialize Book application layers.
	bookRepository := repository.NewRepository(db)
	bookService := service.NewService(bookRepository)
	bookController := controller.NewController(bookService)

	// Initialize the separate GraphQL handler.
	graphqlHandler, err := graphql.NewHandler(bookService)
	if err != nil {
		return fmt.Errorf("failed to initialize Book GraphQL: %w", err)
	}

	// Initialize Gin router and shared middleware.
	router := gin.New()
	router.Use(
		gin.Recovery(),
		middleware.RequestIDMiddleware(),
		middleware.CorrelationIDMiddleware(),
		middleware.RequestLoggingMiddleware(appLogger),
	)

	// Health endpoint.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Book Service is healthy",
		})
	})

	// Swagger UI for REST APIs only.
	router.GET(
		"/swagger/*any",
		ginSwagger.WrapHandler(swaggerFiles.Handler),
	)

	// Register Book REST and GraphQL routes.
	routes.RegisterRoutes(router, bookController, graphqlHandler)

	// Validate the Book Service port.
	port, err := strconv.Atoi(appConfig.Services.BookPort)
	if err != nil || port <= 0 {
		return fmt.Errorf("invalid Book Service port: %s", appConfig.Services.BookPort)
	}

	// Register the service with Consul.
	discoveryClient, err := discovery.NewClient(
		appConfig.Consul.Address,
		appLogger,
	)
	if err != nil {
		return fmt.Errorf("failed to initialize Consul: %w", err)
	}

	serviceInfo := discovery.Service{
		Name:    "book-service",
		ID:      "book-service-1",
		Address: "127.0.0.1",
		Port:    port,
		Tags:    []string{"book", "rest", "graphql"},
	}

	if err := discoveryClient.Register(serviceInfo); err != nil {
		return fmt.Errorf("failed to register Book Service: %w", err)
	}

	// Start the Consul health check.
	healthContext, stopHealthCheck := context.WithCancel(context.Background())
	defer stopHealthCheck()

	healthURL := fmt.Sprintf("http://127.0.0.1:%d/health", port)
	discoveryClient.StartHealthCheck(
		healthContext,
		serviceInfo.ID,
		healthURL,
	)

	// Configure the HTTP server.
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErrors := make(chan error, 1)

	// Start the HTTP server.
	go func() {
		appLogger.Info(
			"Book Service started",
			"port", port,
			"rest_endpoint", "/api/books",
			"swagger_endpoint", "/swagger/index.html",
			"graphql_endpoint", "/graphql",
		)

		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
			return

		}

		serverErrors <- nil
	}()

	// Wait for shutdown signal or server error.
	signalContext, stopSignal := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stopSignal()

	select {
	case err := <-serverErrors:
		if err != nil {
			return fmt.Errorf("Book Service server failed: %w", err)
		}
	case <-signalContext.Done():
		appLogger.Info("Book Service shutdown requested")
	}

	// Stop health checking and gracefully shut down.
	stopHealthCheck()

	shutdownContext, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownContext); err != nil {
		appLogger.Error("Graceful shutdown failed", "error", err)
		if closeErr := server.Close(); closeErr != nil {
			appLogger.Error("Failed to close HTTP server", "error", closeErr)
		}
	}

	// Deregister the service from Consul.
	if err := discoveryClient.Deregister(serviceInfo.ID); err != nil {
		appLogger.Error("Failed to deregister Book Service", "error", err)
	}

	appLogger.Info("Book Service stopped successfully")
	return nil
}
