package graphqlapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/graphql-go/graphql"
	graphqhandler "github.com/graphql-go/handler"
)

// NewHandler creates the GraphQL HTTP handler with GraphiQL enabled.
// The same endpoint supports GraphQL requests and the browser UI.
func NewHandler(schema graphql.Schema) gin.HandlerFunc {
	// Configure the GraphQL handler.
	graphQLHandler := graphqhandler.New(&graphqhandler.Config{
		Schema:   &schema,
		Pretty:   true,
		GraphiQL: true,
	})

	// Forward Gin requests to the GraphQL handler.
	return func(c *gin.Context) {
		graphQLHandler.ServeHTTP(c.Writer, c.Request)
	}
}

// NewHTTPHandler creates a standard HTTP handler for GraphQL.
// This can be used when the application needs net/http instead of Gin.
func NewHTTPHandler(schema graphql.Schema) http.Handler {
	return graphqhandler.New(&graphqhandler.Config{
		Schema:   &schema,
		Pretty:   true,
		GraphiQL: true,
	})
}
