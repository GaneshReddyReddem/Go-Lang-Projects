package graphqlapi

import (
	"net/http"

	"lms/services/book/service"

	"github.com/graphql-go/handler"
)

// NewHandler creates the Book GraphQL HTTP handler with GraphiQL enabled.
func NewHandler(bookService service.Service) (http.Handler, error) {
	// Build the Book GraphQL schema.
	schema, err := NewSchema(bookService)
	if err != nil {
		return nil, err
	}

	// Create the GraphQL handler with the built-in GraphiQL interface.
	graphqlHandler := handler.New(&handler.Config{
		Schema:   &schema,
		Pretty:   true,
		GraphiQL: true,
	})

	return graphqlHandler, nil
}
