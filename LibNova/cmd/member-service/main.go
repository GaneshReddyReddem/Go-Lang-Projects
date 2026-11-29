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
	"lms/services/member/controller"
	graphql "lms/services/member/graphql"
	"lms/services/member/model"
	"lms/services/member/repository"
	"lms/services/member/service"
	"lms/shared/discovery"
	"lms/shared/logger"
	"lms/shared/middleware"

	_ "lms/services/member/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Library Management System - Member Service API
// @version 1.0
// @description REST API documentation for managing library members.
// @BasePath /
func main() {
	if err := run(); err != nil {
		log.Fatal("Member Service failed: ", err)
	}
}

// run initializes and starts the Member Service.
func run() error {
	// Load application configuration.
	appConfig, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize structured logging.
	appLogger, closeLogger, err := logger.New(
		"member-service",
		"logs/member-service.log",
	)
	if err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}
	defer closeLogger()

	// Connect to the Member database.
	db, err := database.Connect(appConfig.MemberDB)
	if err != nil {
		return fmt.Errorf("failed to connect to Member database: %w", err)
	}
	defer func() {
		if err := database.Close(db); err != nil {
			appLogger.Error("Failed to close Member database", "error", err)
		}
	}()

	// Create the Member table if it does not exist.
	if err := db.AutoMigrate(&model.Member{}); err != nil {
		return fmt.Errorf("failed to migrate Member database: %w", err)
	}

	// Initialize Member application layers.
	memberRepository := repository.NewRepository(db)
	memberService := service.NewService(memberRepository)
	memberController := controller.NewController(memberService)

	// Initialize the separate GraphQL handler.
	graphqlHandler, err := graphql.NewHandler(memberService)
	if err != nil {
		return fmt.Errorf("failed to initialize Member GraphQL: %w", err)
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
			"message": "Member Service is healthy",
		})
	})

	// Swagger UI for REST APIs.
	router.GET(
		"/swagger/*any",
		ginSwagger.WrapHandler(swaggerFiles.Handler),
	)

	// Register Member REST and GraphQL routes.
	controller.RegisterRoutes(router, memberController)
	graphql.RegisterRoute(router, graphqlHandler)

	// Register Member credential verification route for Auth Service.
	credentialController := controller.NewCredentialController(memberService)
	controller.RegisterCredentialRoutes(router, credentialController)

	// Validate the Member Service port.
	port, err := strconv.Atoi(appConfig.Services.MemberPort)
	if err != nil || port <= 0 {
		return fmt.Errorf(
			"invalid Member Service port: %s",
			appConfig.Services.MemberPort,
		)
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
		Name:    "member-service",
		ID:      "member-service-1",
		Address: "127.0.0.1",
		Port:    port,
		Tags:    []string{"member", "rest", "graphql"},
	}

	if err := discoveryClient.Register(serviceInfo); err != nil {
		return fmt.Errorf("failed to register Member Service: %w", err)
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
			"Member Service started",
			"port", port,
			"rest_endpoint", "/api/members",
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
			return fmt.Errorf("Member Service server failed: %w", err)
		}
	case <-signalContext.Done():
		appLogger.Info("Member Service shutdown requested")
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
		appLogger.Error("Failed to deregister Member Service", "error", err)
	}

	appLogger.Info("Member Service stopped successfully")
	return nil
}
