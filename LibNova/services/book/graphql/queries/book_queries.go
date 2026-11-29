package queries

import (
	"lms/services/book/graphql/types"

	"github.com/graphql-go/graphql"
)

// BookResolver defines the functions required by Book GraphQL queries.
type BookResolver interface {
	GetBook(params graphql.ResolveParams) (interface{}, error)
	ListBooks(params graphql.ResolveParams) (interface{}, error)
}

// BookListType defines the paginated Book GraphQL response.
var BookListType = graphql.NewObject(graphql.ObjectConfig{
	Name: "BookList",
	Fields: graphql.Fields{
		"books": &graphql.Field{
			Type: graphql.NewList(types.BookType),
		},
		"total_records": &graphql.Field{
			Type: graphql.Int,
		},
		"current_page": &graphql.Field{
			Type: graphql.Int,
		},
		"page_size": &graphql.Field{
			Type: graphql.Int,
		},
		"total_pages": &graphql.Field{
			Type: graphql.Int,
		},
	},
})

// NewBookQueries creates the Book GraphQL query fields.
func NewBookQueries(bookResolver BookResolver) graphql.Fields {
	return graphql.Fields{
		"book": &graphql.Field{
			Type:        types.BookType,
			Description: "Get a book using its ID.",
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.ID),
				},
			},
			Resolve: bookResolver.GetBook,
		},

		"books": &graphql.Field{
			Type:        BookListType,
			Description: "Get books with optional filters, sorting, and pagination.",
			Args: graphql.FieldConfigArgument{
				"page": &graphql.ArgumentConfig{
					Type: graphql.Int,
				},
				"limit": &graphql.ArgumentConfig{
					Type: graphql.Int,
				},
				"title": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
				"author": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
				"category": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
				"sort_by": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
				"sort_order": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
			},
			Resolve: bookResolver.ListBooks,
		},
	}
}
