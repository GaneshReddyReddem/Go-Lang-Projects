package graphqlapi

import (
	"net/http"

	memberService "lms/services/member/service"

	"github.com/graphql-go/handler"
)

// NewHandler creates the Member GraphQL handler with GraphiQL enabled.
func NewHandler(memberSvc memberService.Service) (http.Handler, error) {
	// Build the Member GraphQL schema.
	schema, err := NewSchema(memberSvc)
	if err != nil {
		return nil, err
	}

	// Enable the built-in GraphiQL interface.
	graphqlHandler := handler.New(&handler.Config{
		Schema:   &schema,
		Pretty:   true,
		GraphiQL: true,
	})

	return graphqlHandler, nil
}
