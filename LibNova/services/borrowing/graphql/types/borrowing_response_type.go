package types

import "github.com/graphql-go/graphql"

// BorrowingAPIResponseType defines the standard response
// returned by borrowing mutations.
var BorrowingAPIResponseType = graphql.NewObject(graphql.ObjectConfig{
	Name:        "BorrowingAPIResponse",
	Description: "Standard response for borrowing operations.",
	Fields: graphql.Fields{
		"success": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.Boolean),
			Description: "Indicates whether the operation succeeded.",
		},
		"message": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.String),
			Description: "Describes the operation result.",
		},
		"data": &graphql.Field{
			Type:        BorrowingType,
			Description: "The affected borrowing record.",
		},
	},
})

// BorrowingListResponseType defines the response returned
// when retrieving multiple borrowing records.
var BorrowingListResponseType = graphql.NewObject(graphql.ObjectConfig{
	Name:        "BorrowingListResponse",
	Description: "Response containing borrowing records and pagination details.",
	Fields: graphql.Fields{
		"success": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.Boolean),
			Description: "Indicates whether the operation succeeded.",
		},
		"message": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.String),
			Description: "Describes the operation result.",
		},
		"data": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(BorrowingType))),
			Description: "List of borrowing records.",
		},
		"total": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.Int),
			Description: "Total number of matching borrowing records.",
		},
		"page": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.Int),
			Description: "Current page number.",
		},
		"totalPages": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.Int),
			Description: "Total number of available pages.",
		},
		"limit": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.Int),
			Description: "Maximum number of records per page.",
		},
	},
})
