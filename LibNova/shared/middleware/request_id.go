package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// requestIDContextKey is used to store the Request ID in the request context.
type requestIDContextKey struct{}

// RequestIDMiddleware creates a new unique Request ID for every service request.
// It deliberately does not reuse an incoming X-Request-ID header.
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Generate a new ID for this service's request.
		requestID := uuid.NewString()

		// Store the ID in Gin context for controllers and other middleware.
		c.Set("request_id", requestID)

		// Store the ID in the standard Go context for shared packages.
		ctx := context.WithValue(c.Request.Context(), requestIDContextKey{}, requestID)
		c.Request = c.Request.WithContext(ctx)

		// Return the service's Request ID to the caller.
		c.Header("X-Request-ID", requestID)

		c.Next()
	}
}

// RequestIDFromContext returns the Request ID stored in a Go context.
func RequestIDFromContext(ctx context.Context) string {
	requestID, ok := ctx.Value(requestIDContextKey{}).(string)
	if !ok {
		return ""
	}

	return requestID
}
