package mutations

import (
	"lms/services/borrowing/graphql/inputs"
	"lms/services/borrowing/graphql/types"

	"github.com/graphql-go/graphql"
)

// BorrowingMutationFields defines all GraphQL mutations supported
// by the Borrowing Service.
func BorrowingMutationFields() graphql.Fields {
	return graphql.Fields{

		// Borrow a book for a member.
		"borrowBook": &graphql.Field{
			Type:        types.BorrowingAPIResponseType,
			Description: "Borrow an available book for a member.",
			Args: graphql.FieldConfigArgument{
				"input": &graphql.ArgumentConfig{
					Type:        graphql.NewNonNull(inputs.BorrowInput),
					Description: "Book and member information.",
				},
			},
			Resolve: nil,
		},

		// Return a previously borrowed book.
		"returnBook": &graphql.Field{
			Type:        types.BorrowingAPIResponseType,
			Description: "Return a borrowed book.",
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type:        graphql.NewNonNull(graphql.ID),
					Description: "ID of the borrowing record.",
				},
			},
			Resolve: nil,
		},

		// Delete a borrowing record.
		"deleteBorrowing": &graphql.Field{
			Type:        types.BorrowingAPIResponseType,
			Description: "Delete an eligible borrowing record.",
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type:        graphql.NewNonNull(graphql.ID),
					Description: "ID of the borrowing record.",
				},
			},
			Resolve: nil,
		},
	}
}
