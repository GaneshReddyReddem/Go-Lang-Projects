package graphqlapi

import (
	"lms/services/book/graphql/mutations"
	"lms/services/book/graphql/queries"
	"lms/services/book/graphql/resolver"
	"lms/services/book/service"

	"github.com/graphql-go/graphql"
)

// NewSchema creates the complete Book GraphQL schema.
func NewSchema(bookService service.Service) (graphql.Schema, error) {
	// Create the resolver using the existing Book Service.
	bookResolver := resolver.NewBookResolver(bookService)

	// Create the root Query object.
	queryType := graphql.NewObject(graphql.ObjectConfig{
		Name:        "BookQuery",
		Description: "Queries for retrieving books.",
		Fields:      queries.NewBookQueries(bookResolver),
	})

	// Create the root Mutation object.
	mutationType := graphql.NewObject(graphql.ObjectConfig{
		Name:        "BookMutation",
		Description: "Mutations for creating, updating, and deleting books.",
		Fields:      mutations.NewBookMutations(bookResolver),
	})

	// Combine queries and mutations into the GraphQL schema.
	return graphql.NewSchema(graphql.SchemaConfig{
		Query:    queryType,
		Mutation: mutationType,
	})
}
