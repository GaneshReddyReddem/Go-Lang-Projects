package inputs

import "github.com/graphql-go/graphql"

// BorrowInput defines the information required to borrow a book.
var BorrowInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name:        "BorrowInput",
	Description: "Input required to borrow a book for a member.",
	Fields: graphql.InputObjectConfigFieldMap{
		"bookId": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewNonNull(graphql.Int),
			Description: "ID of the book to borrow.",
		},
		"memberId": &graphql.InputObjectFieldConfig{
			Type:        graphql.NewNonNull(graphql.Int),
			Description: "ID of the member borrowing the book.",
		},
	},
})

// BorrowingFilterInput defines the filters and pagination options
// used when retrieving borrowing records.
var BorrowingFilterInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name:        "BorrowingFilterInput",
	Description: "Filters, sorting, and pagination for borrowing records.",
	Fields: graphql.InputObjectConfigFieldMap{
		"bookId": &graphql.InputObjectFieldConfig{
			Type:        graphql.Int,
			Description: "Filter records by book ID.",
		},
		"memberId": &graphql.InputObjectFieldConfig{
			Type:        graphql.Int,
			Description: "Filter records by member ID.",
		},
		"status": &graphql.InputObjectFieldConfig{
			Type:        graphql.String,
			Description: "Filter by borrowing status: borrowed or returned.",
		},
		"page": &graphql.InputObjectFieldConfig{
			Type:         graphql.Int,
			Description:  "Page number. Defaults to 1.",
			DefaultValue: 1,
		},
		"limit": &graphql.InputObjectFieldConfig{
			Type:         graphql.Int,
			Description:  "Number of records per page. Defaults to 10.",
			DefaultValue: 10,
		},
		"sortBy": &graphql.InputObjectFieldConfig{
			Type:         graphql.String,
			Description:  "Field used for sorting. Defaults to id.",
			DefaultValue: "id",
		},
		"sortOrder": &graphql.InputObjectFieldConfig{
			Type:         graphql.String,
			Description:  "Sorting direction: ASC or DESC. Defaults to ASC.",
			DefaultValue: "ASC",
		},
	},
})
