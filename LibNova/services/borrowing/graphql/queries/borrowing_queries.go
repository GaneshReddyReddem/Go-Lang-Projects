package queries

import (
	"lms/services/borrowing/graphql/inputs"
	"lms/services/borrowing/graphql/types"

	"github.com/graphql-go/graphql"
)

// BorrowingQueryFields defines all GraphQL queries supported by
// the Borrowing Service.
func BorrowingQueryFields() graphql.Fields {
	return graphql.Fields{

		// Retrieve one borrowing record using its ID.
		"borrowing": &graphql.Field{
			Type:        types.BorrowingType,
			Description: "Retrieve a borrowing record by its ID.",
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type:        graphql.NewNonNull(graphql.ID),
					Description: "ID of the borrowing record.",
				},
			},
			Resolve: nil,
		},

		// Retrieve borrowing records with optional filters,
		// sorting, and pagination.
		"borrowings": &graphql.Field{
			Type:        types.BorrowingListResponseType,
			Description: "Retrieve borrowing records with filtering, sorting, and pagination.",
			Args: graphql.FieldConfigArgument{
				"filter": &graphql.ArgumentConfig{
					Type:        inputs.BorrowingFilterInput,
					Description: "Optional filters and pagination settings.",
				},
			},
			Resolve: nil,
		},
	}
}
