package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// correlationIDContextKey stores the Correlation ID in the request context.
type correlationIDContextKey struct{}

// CorrelationIDMiddleware preserves the incoming Correlation ID.
// If no Correlation ID is supplied, it creates one for independent service testing.
func CorrelationIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Read the Correlation ID passed by the API Gateway or another service.
		correlationID := c.GetHeader("X-Correlation-ID")

		// Generate an ID only when the incoming request does not have one.
		if correlationID == "" {
			correlationID = uuid.NewString()
		}

		// Store the unchanged Correlation ID in Gin context.
		c.Set("correlation_id", correlationID)

		// Store it in the standard Go context for shared packages.
		ctx := context.WithValue(c.Request.Context(), correlationIDContextKey{}, correlationID)
		c.Request = c.Request.WithContext(ctx)

		// Return the same Correlation ID to the caller.
		c.Header("X-Correlation-ID", correlationID)

		c.Next()
	}
}

// CorrelationIDFromContext returns the Correlation ID stored in a Go context.
func CorrelationIDFromContext(ctx context.Context) string {
	correlationID, ok := ctx.Value(correlationIDContextKey{}).(string)
	if !ok {
		return ""
	}

	return correlationID
}
