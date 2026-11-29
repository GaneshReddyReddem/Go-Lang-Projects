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
	"lms/services/borrowing/controller"
	graphqlapi "lms/services/borrowing/graphql"
	"lms/services/borrowing/model"
	"lms/services/borrowing/repository"
	borrowingservice "lms/services/borrowing/service"
	"lms/shared/discovery"
	"lms/shared/httpclient"
	"lms/shared/logger"
	"lms/shared/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "lms/services/borrowing/docs"
)

// @title Borrowing Service API
// @version 1.0
// @description REST API documentation for the Library Management System Borrowing Service.
// @host localhost:8083
// @BasePath /
// @schemes http

// main starts the Borrowing Service and connects all application components.
func main() {
	// Load application configuration.
	appConfig, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Convert the configured service port into an integer.
	servicePort, err := strconv.Atoi(appConfig.Services.BorrowingPort)
	if err != nil {
		log.Fatalf("Invalid borrowing service port: %v", err)
	}

	// Create the structured application logger.
	appLogger, closeLogger, err := logger.New(
		"borrowing-service",
		"logs/borrowing-service.log",
	)
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}
	defer closeLogger()

	// Connect to the Borrowing PostgreSQL database.
	db, err := database.Connect(appConfig.BorrowingDB)
	if err != nil {
		appLogger.Error("Failed to connect to borrowing database", "error", err)
		return
	}
	defer database.Close(db)

	// Create the borrowing database table if it does not exist.
	if err := db.AutoMigrate(&model.Borrowing{}); err != nil {
		appLogger.Error("Failed to migrate borrowing database", "error", err)
		return
	}

	// Create the Consul discovery client.
	discoveryClient, err := discovery.NewClient(
		appConfig.Consul.Address,
		appLogger,
	)
	if err != nil {
		appLogger.Error("Failed to create Consul client", "error", err)
		return
	}

	// Create the shared HTTP client.
	sharedHTTPClient, err := httpclient.NewClient(httpclient.Config{
		TimeoutSeconds: 10,
		MaxRetries:     2,
	})
	if err != nil {
		appLogger.Error("Failed to create shared HTTP client", "error", err)
		return
	}
	defer sharedHTTPClient.CloseIdleConnections()

	// Create the borrowing repository.
	borrowingRepository := repository.NewRepository(db)

	// Create the borrowing service.
	borrowingService := borrowingservice.NewService(
		borrowingRepository,
		sharedHTTPClient,
		discoveryClient,
		appLogger,
	)

	// Create the REST controller.
	borrowingController := controller.NewController(borrowingService)

	// Create the GraphQL schema.
	graphQLSchema, err := graphqlapi.NewSchema(borrowingService)
	if err != nil {
		appLogger.Error("Failed to create GraphQL schema", "error", err)
		return
	}

	// Create the GraphQL handler with GraphiQL enabled.
	graphQLHandler := graphqlapi.NewHandler(graphQLSchema)

	// Create the Gin router.
	router := gin.New()

	// Add recovery, Request ID, and structured request logging.
	// Correlation ID generation is intentionally handled by the API Gateway.
	router.Use(gin.Recovery())
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.RequestLoggingMiddleware(appLogger))

	// Register the health-check endpoint.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Borrowing Service is healthy",
		})
	})

	// Register all borrowing REST endpoints.
	controller.RegisterRoutes(router, borrowingController)

	// Register GraphQL API and GraphiQL UI.
	router.Any("/graphql", graphQLHandler)

	// Register Swagger documentation.
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Prepare Consul service registration details.
	serviceID := "borrowing-service-1"
	healthURL := fmt.Sprintf("http://127.0.0.1:%d/health", servicePort)

	consulService := discovery.Service{
		Name:    "borrowing-service",
		ID:      serviceID,
		Address: "127.0.0.1",
		Port:    servicePort,
		Tags:    []string{"borrowing", "rest", "graphql"},
	}

	// Register the Borrowing Service with Consul.
	if err := discoveryClient.Register(consulService); err != nil {
		appLogger.Error("Failed to register borrowing service with Consul", "error", err)
		return
	}

	// Start the Consul health check.
	healthContext, cancelHealthCheck := context.WithCancel(context.Background())
	defer cancelHealthCheck()

	discoveryClient.StartHealthCheck(
		healthContext,
		serviceID,
		healthURL,
	)

	// Create the HTTP server.
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", servicePort),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Start the HTTP server.
	go func() {
		appLogger.Info(
			"Borrowing Service started",
			"port", servicePort,
			"rest", fmt.Sprintf("http://localhost:%d/api/borrowings", servicePort),
			"graphql", fmt.Sprintf("http://localhost:%d/graphql", servicePort),
			"swagger", fmt.Sprintf("http://localhost:%d/swagger/index.html", servicePort),
		)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			appLogger.Error("Borrowing Service server failed", "error", err)
		}
	}()

	// Wait for an operating-system shutdown signal.
	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, syscall.SIGINT, syscall.SIGTERM)
	<-signalChannel

	appLogger.Info("Shutting down Borrowing Service")

	// Stop the Consul health check.
	cancelHealthCheck()

	// Allow active HTTP requests to finish.
	shutdownContext, cancelShutdown := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownContext); err != nil {
		appLogger.Error("Graceful server shutdown failed", "error", err)
	}

	// Remove the service registration from Consul.
	if err := discoveryClient.Deregister(serviceID); err != nil {
		appLogger.Error("Failed to deregister borrowing service", "error", err)
	}

	appLogger.Info("Borrowing Service stopped")
}
