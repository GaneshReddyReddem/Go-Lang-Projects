package mutations

import (
	"lms/services/book/graphql/types"

	"github.com/graphql-go/graphql"
)

// BookMutationResolver defines the functions required by Book mutations.
type BookMutationResolver interface {
	CreateBook(params graphql.ResolveParams) (interface{}, error)
	UpdateBook(params graphql.ResolveParams) (interface{}, error)
	DeleteBook(params graphql.ResolveParams) (interface{}, error)
}

// NewBookMutations creates the Book GraphQL mutation fields.
func NewBookMutations(bookResolver BookMutationResolver) graphql.Fields {
	return graphql.Fields{
		"createBook": &graphql.Field{
			Type:        types.BookType,
			Description: "Create a new book.",
			Args: graphql.FieldConfigArgument{
				"title": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.String),
				},
				"author": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.String),
				},
				"isbn": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.String),
				},
				"category": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.String),
				},
				"publisher": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
				"total_copies": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.Int),
				},
				"description": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
			},
			Resolve: bookResolver.CreateBook,
		},

		"updateBook": &graphql.Field{
			Type:        types.BookType,
			Description: "Update an existing book using its ID.",
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.ID),
				},
				"title": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.String),
				},
				"author": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.String),
				},
				"isbn": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.String),
				},
				"category": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.String),
				},
				"publisher": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
				"total_copies": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.Int),
				},
				"description": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
			},
			Resolve: bookResolver.UpdateBook,
		},

		"deleteBook": &graphql.Field{
			Type:        graphql.Boolean,
			Description: "Delete a book using its ID. Returns true when successful.",
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.ID),
				},
			},
			Resolve: bookResolver.DeleteBook,
		},
	}
}
