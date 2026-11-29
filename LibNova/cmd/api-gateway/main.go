package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"lms/config"
	"lms/shared/discovery"
	"lms/shared/httpclient"
	"lms/shared/logger"
	"lms/shared/middleware"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// gatewayApp contains the shared components used by the API Gateway.
type gatewayApp struct {
	config     *config.Config
	consul     discovery.Client
	httpClient httpclient.Client
	logger     *slog.Logger

	breakers   map[string]*circuitBreaker
	breakersMu sync.Mutex
}

// circuitBreaker prevents repeated calls to a failing service.
type circuitBreaker struct {
	mu          sync.Mutex
	failures    int
	limit       int
	openedAt    time.Time
	open        bool
	resetAfter  time.Duration
}

// main starts the API Gateway and registers its routes.
func main() {
	// Load application configuration.
	appConfig, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("failed to load configuration: %v", err))
	}

	// The JWT secret is required to validate login tokens.
	if strings.TrimSpace(appConfig.JWT.Secret) == "" {
		panic("JWT_SECRET must be configured in .env")
	}

	// Create the application logger.
	appLogger, closeLogger, err := logger.New(
		"api-gateway",
		"logs/api-gateway.log",
	)
	if err != nil {
		panic(fmt.Sprintf("failed to create logger: %v", err))
	}
	defer closeLogger()

	// Create the Consul client.
	consulClient, err := discovery.NewClient(
		appConfig.Consul.Address,
		appLogger,
	)
	if err != nil {
		panic(fmt.Sprintf("failed to create Consul client: %v", err))
	}

	// Create the shared HTTP client.
	sharedHTTPClient, err := httpclient.NewClient(httpclient.Config{
		TimeoutSeconds: appConfig.HTTP.TimeoutSeconds,
		MaxRetries:     appConfig.HTTP.MaxRetries,
	})
	if err != nil {
		panic(fmt.Sprintf("failed to create HTTP client: %v", err))
	}
	defer sharedHTTPClient.CloseIdleConnections()

	// Initialize the Gateway application.
	app := &gatewayApp{
		config:     appConfig,
		consul:     consulClient,
		httpClient: sharedHTTPClient,
		logger:     appLogger,
		breakers:   make(map[string]*circuitBreaker),
	}

	// Create one circuit breaker for each downstream service.
	app.initializeCircuitBreakers()

	// Create the Gin router.
	router := gin.New()

	// Generate a fresh Correlation ID at the Gateway.
	router.Use(gatewayCorrelationIDMiddleware())

	// Generate a separate Request ID for the Gateway.
	router.Use(middleware.RequestIDMiddleware())

	// Log requests using the shared structured logger.
	router.Use(middleware.RequestLoggingMiddleware(appLogger))

	// Recover from unexpected request errors.
	router.Use(gin.Recovery())

	// Public health endpoint.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "api-gateway",
			"status":  "healthy",
		})
	})

	// Create proxies for the existing services.
	authProxy := app.newServiceProxy("auth-service")
	bookProxy := app.newServiceProxy("book-service")
	memberProxy := app.newServiceProxy("member-service")
	borrowingProxy := app.newServiceProxy("borrowing-service")

	// Login is public. Auth Service validates credentials and issues the JWT.
	router.POST("/api/auth/login", authProxy)

	// All remaining business endpoints require a valid JWT.
	protected := router.Group("/")
	protected.Use(app.authMiddleware())

	// Register Book Service endpoints.
	registerBookRoutes(protected, bookProxy)

	// Register Member Service endpoints.
	registerMemberRoutes(protected, memberProxy)

	// Register Borrowing Service endpoints.
	registerBorrowingRoutes(protected, app, borrowingProxy)

	// Register the single Gateway GraphQL endpoint.
	protected.POST(
		"/graphql",
		newGraphQLGatewayHandler(
			bookProxy,
			memberProxy,
			borrowingProxy,
		),
	)

	// Register the Gateway Swagger UI and OpenAPI document.
	registerGatewaySwagger(router)

	// Register the Gateway with Consul.
	gatewayPort, err := strconv.Atoi(appConfig.Services.GatewayPort)
	if err != nil || gatewayPort <= 0 {
		panic("invalid GATEWAY_PORT configuration")
	}

	const gatewayServiceID = "api-gateway-1"

	gatewayService := discovery.Service{
		Name:    "api-gateway",
		ID:      gatewayServiceID,
		Address: "127.0.0.1",
		Port:    gatewayPort,
		Tags:    []string{"api-gateway", "lms"},
	}

	if err := consulClient.Register(gatewayService); err != nil {
		panic(fmt.Sprintf("failed to register Gateway with Consul: %v", err))
	}

	// Remove the Gateway registration when it stops.
	defer func() {
		if err := consulClient.Deregister(gatewayServiceID); err != nil {
			appLogger.Error("Failed to deregister Gateway", "error", err)
		}
	}()

	// Start the Gateway health check in Consul.
	healthContext, cancelHealthCheck := context.WithCancel(context.Background())
	defer cancelHealthCheck()

	consulClient.StartHealthCheck(
		healthContext,
		gatewayServiceID,
		fmt.Sprintf("http://127.0.0.1:%d/health", gatewayPort),
	)

	appLogger.Info(
		"API Gateway started",
		"port", gatewayPort,
		"health_endpoint", "/health",
		"swagger_endpoint", "/swagger/index.html",
		"graphql_endpoint", "/graphql",
	)

	// Start the Gateway HTTP server.
	serverAddress := fmt.Sprintf(":%d", gatewayPort)
	if err := router.Run(serverAddress); err != nil {
		appLogger.Error("API Gateway stopped", "error", err)
	}
}

// gatewayCorrelationIDMiddleware always creates a new Correlation ID.
//
// The shared middleware then stores that ID in the request context.
// The shared HTTP client propagates it to downstream services.
func gatewayCorrelationIDMiddleware() gin.HandlerFunc {
	sharedMiddleware := middleware.CorrelationIDMiddleware()

	return func(c *gin.Context) {
		// Do not trust a Correlation ID supplied by the external client.
		c.Request.Header.Del("X-Correlation-ID")

		// The shared middleware creates and stores a new ID.
		sharedMiddleware(c)
	}
}

// initializeCircuitBreakers creates independent breakers for services.
func (app *gatewayApp) initializeCircuitBreakers() {
	limit := app.config.HTTP.BreakerLimit
	if limit <= 0 {
		limit = 5
	}

	serviceNames := []string{
		"auth-service",
		"book-service",
		"member-service",
		"borrowing-service",
	}

	for _, serviceName := range serviceNames {
		app.breakers[serviceName] = &circuitBreaker{
			limit:      limit,
			resetAfter: 15 * time.Second,
		}
	}
}

// allow checks whether a request can pass through the circuit breaker.
func (b *circuitBreaker) allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.open {
		return true
	}

	// Allow requests again after the reset period.
	if time.Since(b.openedAt) >= b.resetAfter {
		b.open = false
		b.failures = 0
		return true
	}

	return false
}

// recordSuccess resets the failure count after a successful response.
func (b *circuitBreaker) recordSuccess() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.failures = 0
	b.open = false
}

// recordFailure increases the failure count.
func (b *circuitBreaker) recordFailure() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.failures++

	// Open the circuit after the configured number of failures.
	if b.failures >= b.limit {
		b.open = true
		b.openedAt = time.Now()
	}
}

// getCircuitBreaker returns the breaker for a downstream service.
func (app *gatewayApp) getCircuitBreaker(serviceName string) *circuitBreaker {
	app.breakersMu.Lock()
	defer app.breakersMu.Unlock()

	return app.breakers[serviceName]
}

// newServiceProxy creates a reusable proxy for a downstream service.
func (app *gatewayApp) newServiceProxy(serviceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		breaker := app.getCircuitBreaker(serviceName)
		if breaker == nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "circuit breaker is not configured",
			})
			return
		}

		// Stop requests while the circuit is open.
		if !breaker.allow() {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error":   "downstream service temporarily unavailable",
				"service": serviceName,
			})
			return
		}

		// Find a healthy service instance through Consul.
		instances, err := app.consul.Discover(serviceName)
		if err != nil || len(instances) == 0 {
			app.logger.Error(
				"Service discovery failed",
				"service", serviceName,
				"error", err,
			)

			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error":   "service is unavailable",
				"service": serviceName,
			})
			return
		}

		instance := instances[0]
		if instance.Address == "" || instance.Port <= 0 {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "invalid service address",
				"service": serviceName,
			})
			return
		}

		// Build the downstream service URL.
		targetURL := url.URL{
			Scheme: "http",
			Host: net.JoinHostPort(
				instance.Address,
				strconv.Itoa(instance.Port),
			),
			Path:     c.Request.URL.Path,
			RawPath:  c.Request.URL.RawPath,
			RawQuery: c.Request.URL.RawQuery,
		}

		// Read the incoming request body.
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "unable to read request body",
			})
			return
		}

		// Forward the required request headers.
		headers := make(map[string]string)

		for _, headerName := range []string{
			"Authorization",
			"Content-Type",
			"Accept",
		} {
			value := c.GetHeader(headerName)
			if value != "" {
				headers[headerName] = value
			}
		}

		// The shared HTTP client adds the Correlation ID from context.
		response, err := app.httpClient.Do(
			c.Request.Context(),
			c.Request.Method,
			targetURL.String(),
			body,
			headers,
		)
		if err != nil {
			breaker.recordFailure()

			app.logger.Error(
				"Downstream request failed",
				"service", serviceName,
				"error", err,
			)

			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "unable to contact downstream service",
				"service": serviceName,
			})
			return
		}

		// ReadResponseBody also closes the downstream response body.
		responseBody, err := httpclient.ReadResponseBody(response)
		if err != nil {
			breaker.recordFailure()

			c.JSON(http.StatusBadGateway, gin.H{
				"error": "unable to read downstream response",
			})
			return
		}

		// A server error counts as a downstream failure.
		if response.StatusCode >= http.StatusInternalServerError {
			breaker.recordFailure()
		} else {
			breaker.recordSuccess()
		}

		// Copy useful response headers.
		for _, headerName := range []string{
			"Content-Type",
			"Location",
			"Cache-Control",
		} {
			value := response.Header.Get(headerName)
			if value != "" {
				c.Header(headerName, value)
			}
		}

		// Return the downstream status and response body.
		c.Data(
			response.StatusCode,
			response.Header.Get("Content-Type"),
			responseBody,
		)
	}
}

// authMiddleware validates the JWT issued by the Auth Service.
func (app *gatewayApp) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorization := strings.TrimSpace(c.GetHeader("Authorization"))
		parts := strings.SplitN(authorization, " ", 2)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") ||
			strings.TrimSpace(parts[1]) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "provide Authorization: Bearer <token>",
			})
			return
		}

		// Parse and validate the token using the configured secret.
		claims := jwt.MapClaims{}

		token, err := jwt.ParseWithClaims(
			parts[1],
			claims,
			func(token *jwt.Token) (interface{}, error) {
				if token.Method != jwt.SigningMethodHS256 {
					return nil, jwt.ErrSignatureInvalid
				}

				return []byte(app.config.JWT.Secret), nil
			},
			jwt.WithValidMethods([]string{"HS256"}),
			jwt.WithExpirationRequired(),
		)

		if err != nil || token == nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired token",
			})
			return
		}

		// Read the username from the JWT claims.
		username, _ := claims["username"].(string)
		if username == "" {
			username, _ = claims["sub"].(string)
		}

		// Read and normalize the role.
		role, _ := claims["role"].(string)
		role = strings.ToLower(strings.TrimSpace(role))

		if username == "" || (role != "admin" && role != "member") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token claims",
			})
			return
		}

		// Read the member ID. Admin accounts may use ID zero.
		userID, ok := readUserIDClaim(claims)
		if !ok || (role == "member" && userID == 0) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid user ID in token",
			})
			return
		}

		// Store authenticated details for authorization checks.
		c.Set("username", username)
		c.Set("role", role)
		c.Set("user_id", userID)

		c.Next()
	}
}

// readUserIDClaim reads the user ID from supported JWT claim names.
func readUserIDClaim(claims jwt.MapClaims) (uint64, bool) {
	value, exists := claims["user_id"]
	if !exists {
		value, exists = claims["userId"]
	}
	if !exists {
		return 0, false
	}

	switch id := value.(type) {
	case float64:
		if id < 0 || id != float64(uint64(id)) {
			return 0, false
		}
		return uint64(id), true

	case json.Number:
		parsedID, err := strconv.ParseUint(string(id), 10, 64)
		return parsedID, err == nil

	case string:
		parsedID, err := strconv.ParseUint(id, 10, 64)
		return parsedID, err == nil

	default:
		return 0, false
	}
}

// adminOnly allows only Admin users to continue.
func adminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("role") != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "only Admin can perform this operation",
			})
			return
		}

		c.Next()
	}
}

// registerBookRoutes registers the public Book Service routes.
func registerBookRoutes(
	router *gin.RouterGroup,
	bookProxy gin.HandlerFunc,
) {
	books := router.Group("/api/books")

	// Admin and Member can read books.
	books.GET("", bookProxy)
	books.GET("/:id", bookProxy)

	// Only Admin can manage book records.
	books.POST("", adminOnly(), bookProxy)
	books.PUT("/:id", adminOnly(), bookProxy)
	books.DELETE("/:id", adminOnly(), bookProxy)
}

// registerMemberRoutes registers the public Member Service routes.
func registerMemberRoutes(
	router *gin.RouterGroup,
	memberProxy gin.HandlerFunc,
) {
	members := router.Group("/api/members")

	// Only Admin can list and create members.
	members.GET("", adminOnly(), memberProxy)
	members.POST("", adminOnly(), memberProxy)

	// Admin can access any member. A Member can access only their own ID.
	members.GET("/:id", requireOwnMemberID(), memberProxy)

	// Only Admin can update or delete member records.
	members.PUT("/:id", adminOnly(), memberProxy)
	members.DELETE("/:id", adminOnly(), memberProxy)
}

// requireOwnMemberID prevents a Member from accessing another Member's profile.
func requireOwnMemberID() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("role") == "admin" {
			c.Next()
			return
		}

		requestedID, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil || requestedID == 0 {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": "invalid member ID",
			})
			return
		}

		userID, exists := c.Get("user_id")
		if !exists || userID != requestedID {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "you can access only your own member details",
			})
			return
		}

		c.Next()
	}
}

// registerBorrowingRoutes registers the public Borrowing Service routes.
func registerBorrowingRoutes(
	router *gin.RouterGroup,
	app *gatewayApp,
	borrowingProxy gin.HandlerFunc,
) {
	borrowings := router.Group("/api/borrowings")

	// Members can borrow books. Their Member ID comes from the JWT.
	borrowings.POST("", forceMemberIDInBody(), borrowingProxy)

	// Members can view only their own borrowing history.
	borrowings.GET("", forceMemberIDInQuery(), borrowingProxy)

	// Members can access an individual borrowing only when it belongs to them.
	borrowings.GET(
		"/:id",
		app.requireBorrowingOwner(),
		borrowingProxy,
	)

	// Members can return their own borrowings.
	borrowings.POST(
		"/:id/return",
		app.requireBorrowingOwner(),
		borrowingProxy,
	)

	// Only Admin can delete borrowing records.
	borrowings.DELETE("/:id", adminOnly(), borrowingProxy)
}

// forceMemberIDInQuery prevents Members from choosing another Member's history.
func forceMemberIDInQuery() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("role") == "member" {
			userID, exists := c.Get("user_id")
			if !exists {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error": "member ID is missing from token",
				})
				return
			}

			query := c.Request.URL.Query()
			query.Set("member_id", fmt.Sprint(userID))
			c.Request.URL.RawQuery = query.Encode()
		}

		c.Next()
	}
}

// forceMemberIDInBody replaces a Member-supplied ID with the JWT Member ID.
func forceMemberIDInBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("role") != "member" {
			c.Next()
			return
		}

		userID, exists := c.Get("user_id")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "member ID is missing from token",
			})
			return
		}

		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": "unable to read borrowing request",
			})
			return
		}

		var request map[string]interface{}
		if err := json.Unmarshal(body, &request); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": "invalid borrowing request body",
			})
			return
		}

		// Ignore any Member ID supplied by the client.
		request["member_id"] = userID

		updatedBody, err := json.Marshal(request)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "unable to prepare borrowing request",
			})
			return
		}

		c.Request.Body = io.NopCloser(strings.NewReader(string(updatedBody)))
		c.Request.ContentLength = int64(len(updatedBody))

		c.Next()
	}
}

// requireBorrowingOwner checks that a Member owns the requested borrowing.
func (app *gatewayApp) requireBorrowingOwner() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("role") == "admin" {
			c.Next()
			return
		}

		userID, exists := c.Get("user_id")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "member ID is missing from token",
			})
			return
		}

		borrowingID := c.Param("id")
		if _, err := strconv.ParseUint(borrowingID, 10, 64); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": "invalid borrowing ID",
			})
			return
		}

		// Discover the Borrowing Service.
		instances, err := app.consul.Discover("borrowing-service")
		if err != nil || len(instances) == 0 {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": "Borrowing Service is unavailable",
			})
			return
		}

		instance := instances[0]
		if instance.Address == "" || instance.Port <= 0 {
			c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": "invalid Borrowing Service address",
			})
			return
		}

		// Retrieve the borrowing record before allowing access.
		targetURL := fmt.Sprintf(
			"http://%s/api/borrowings/%s",
			net.JoinHostPort(instance.Address, strconv.Itoa(instance.Port)),
			url.PathEscape(borrowingID),
		)

		response, err := app.httpClient.Do(
			c.Request.Context(),
			http.MethodGet,
			targetURL,
			nil,
			map[string]string{
				"Authorization": c.GetHeader("Authorization"),
				"Accept":        "application/json",
			},
		)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": "unable to verify borrowing ownership",
			})
			return
		}

		responseBody, err := httpclient.ReadResponseBody(response)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": "unable to read borrowing details",
			})
			return
		}

		if response.StatusCode != http.StatusOK {
			c.Data(
				response.StatusCode,
				response.Header.Get("Content-Type"),
				responseBody,
			)
			c.Abort()
			return
		}

		var responseData interface{}
		if err := json.Unmarshal(responseBody, &responseData); err != nil {
			c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": "invalid Borrowing Service response",
			})
			return
		}

		ownerID, found := findMemberID(responseData)
		if !found {
			c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": "Member ID was not found in borrowing response",
			})
			return
		}

		if fmt.Sprint(ownerID) != fmt.Sprint(userID) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "you can access only your own borrowing records",
			})
			return
		}

		c.Next()
	}
}

// findMemberID searches a JSON response for member_id or memberId.
func findMemberID(value interface{}) (uint64, bool) {
	switch data := value.(type) {
	case map[string]interface{}:
		for key, item := range data {
			normalizedKey := strings.ToLower(
				strings.ReplaceAll(key, "_", ""),
			)

			if normalizedKey == "memberid" {
				switch id := item.(type) {
				case float64:
					if id >= 0 && id == float64(uint64(id)) {
						return uint64(id), true
					}
				case string:
					parsedID, err := strconv.ParseUint(id, 10, 64)
					if err == nil {
						return parsedID, true
					}
				}
			}
		}

		for _, item := range data {
			if id, found := findMemberID(item); found {
				return id, true
			}
		}

	case []interface{}:
		for _, item := range data {
			if id, found := findMemberID(item); found {
				return id, true
			}
		}
	}

	return 0, false
}