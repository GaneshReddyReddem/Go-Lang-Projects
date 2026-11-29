package graphqlapi

import (
	"fmt"

	"lms/services/borrowing/graphql/mutations"
	"lms/services/borrowing/graphql/queries"
	"lms/services/borrowing/graphql/resolver"
	"lms/services/borrowing/service"

	"github.com/graphql-go/graphql"
)

// NewSchema creates the complete Borrowing Service GraphQL schema.
// It connects every query and mutation to the Borrowing Service resolver.
func NewSchema(borrowingService service.Service) (graphql.Schema, error) {
	// Create the resolver using the Borrowing Service.
	borrowingResolver := resolver.NewBorrowingResolver(borrowingService)

	// Create all query fields.
	queryFields := queries.BorrowingQueryFields()

	// Connect each query to its resolver method.
	queryFields["borrowing"].Resolve = borrowingResolver.Borrowing
	queryFields["borrowings"].Resolve = borrowingResolver.Borrowings

	// Create the root query object.
	queryType := graphql.NewObject(graphql.ObjectConfig{
		Name:        "BorrowingQuery",
		Description: "Queries for retrieving borrowing records.",
		Fields:      queryFields,
	})

	// Create all mutation fields.
	mutationFields := mutations.BorrowingMutationFields()

	// Connect each mutation to its resolver method.
	mutationFields["borrowBook"].Resolve = borrowingResolver.BorrowBook
	mutationFields["returnBook"].Resolve = borrowingResolver.ReturnBook
	mutationFields["deleteBorrowing"].Resolve = borrowingResolver.DeleteBorrowing

	// Create the root mutation object.
	mutationType := graphql.NewObject(graphql.ObjectConfig{
		Name:        "BorrowingMutation",
		Description: "Mutations for managing borrowing records.",
		Fields:      mutationFields,
	})

	// Build the complete GraphQL schema.
	schema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query:    queryType,
		Mutation: mutationType,
	})
	if err != nil {
		return graphql.Schema{}, fmt.Errorf("failed to create borrowing GraphQL schema: %w", err)
	}

	return schema, nil
}
