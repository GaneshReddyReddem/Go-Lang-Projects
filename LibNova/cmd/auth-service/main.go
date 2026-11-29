package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"lms/config"
	"lms/services/auth/controller"
	"lms/services/auth/service"
	"lms/shared/discovery"
	"lms/shared/httpclient"
	"lms/shared/logger"
	"lms/shared/middleware"
)

func main() {
	// Load the complete application configuration.
	appConfig, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load application configuration: %v", err)
	}

	// Validate the Admin credentials.
	if appConfig.Admin.Username == "" || appConfig.Admin.Password == "" {
		log.Fatal("Admin credentials are not configured")
	}

	// Validate the JWT secret.
	if len(appConfig.JWT.Secret) < 32 {
		log.Fatal("JWT secret must contain at least 32 characters")
	}

	// Validate the JWT expiration duration.
	if appConfig.JWT.ExpirationHours <= 0 {
		log.Fatal("JWT expiration hours must be positive")
	}

	// Initialize the centralized structured logger.
	appLogger, closeLogger, err := logger.New(
		"auth-service",
		"logs/auth-service.log",
	)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer closeLogger()

	// Initialize Consul service discovery.
	discoveryClient, err := discovery.NewClient(
		appConfig.Consul.Address,
		appLogger,
	)
	if err != nil {
		appLogger.Error("Failed to initialize Consul", "error", err)
		return
	}

	// Create the shared HTTP client for Member Service communication.
	sharedHTTPClient, err := httpclient.NewClient(httpclient.Config{
		TimeoutSeconds: 10,
		MaxRetries:     2,
	})
	if err != nil {
		appLogger.Error("Failed to initialize HTTP client", "error", err)
		return
	}
	defer sharedHTTPClient.CloseIdleConnections()

	// Create the Auth Service implementation.
	authService := service.NewService(
		appConfig.Admin.Username,
		appConfig.Admin.Password,
		appConfig.JWT.Secret,
		time.Duration(appConfig.JWT.ExpirationHours)*time.Hour,
		sharedHTTPClient,
		discoveryClient,
		appLogger,
	)

	// Create the Auth Controller.
	authController := controller.NewAuthController(authService)

	// Initialize the Gin router.
	router := gin.New()

	// Register recovery and request logging middleware.
	router.Use(gin.Recovery())
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.RequestLoggingMiddleware(appLogger))

	// Register the health endpoint.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Auth Service is healthy",
		})
	})

	// Register authentication routes.
	controller.RegisterRoutes(router, authController)

	// Create the HTTP server.
	server := &http.Server{
		Addr:              fmt.Sprintf(":%s", appConfig.Services.AuthPort),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Register Auth Service with Consul.
	serviceID := "auth-service-1"

	consulService := discovery.Service{
		Name:    "auth-service",
		ID:      serviceID,
		Address: "127.0.0.1",
		Port:    mustPort(appConfig.Services.AuthPort),
		Tags:    []string{"auth", "rest"},
	}

	if err := discoveryClient.Register(consulService); err != nil {
		appLogger.Error("Failed to register Auth Service with Consul", "error", err)
		return
	}

	// Create a context for the Consul health check.
	healthContext, cancelHealthCheck := context.WithCancel(context.Background())

	// Start the Consul health check.
	healthURL := fmt.Sprintf(
		"http://127.0.0.1:%s/health",
		appConfig.Services.AuthPort,
	)
	discoveryClient.StartHealthCheck(healthContext, serviceID, healthURL)

	// Start the HTTP server in a separate goroutine.
	serverErrors := make(chan error, 1)

	go func() {
		appLogger.Info("Auth Service started", "port", appConfig.Services.AuthPort)
		serverErrors <- server.ListenAndServe()
	}()

	// Wait for a shutdown signal or server error.
	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, os.Interrupt, syscall.SIGTERM)

	select {
	case signalValue := <-signalChannel:
		appLogger.Info("Shutdown signal received", "signal", signalValue)

	case serverErr := <-serverErrors:
		if !errors.Is(serverErr, http.ErrServerClosed) {
			appLogger.Error("Auth Service server stopped", "error", serverErr)
		}
	}

	// Stop the Consul health check.
	cancelHealthCheck()

	// Gracefully shut down the HTTP server.
	shutdownContext, cancelShutdown := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownContext); err != nil {
		appLogger.Error("Failed to shut down Auth Service", "error", err)
	}

	// Deregister Auth Service from Consul.
	if err := discoveryClient.Deregister(serviceID); err != nil {
		appLogger.Error("Failed to deregister Auth Service", "error", err)
	}

	appLogger.Info("Auth Service stopped")
}

// mustPort converts a configured service port into an integer.
func mustPort(port string) int {
	var value int
	_, err := fmt.Sscanf(port, "%d", &value)
	if err != nil || value <= 0 || value > 65535 {
		log.Fatalf("Invalid Auth Service port: %s", port)
	}
	return value
}
