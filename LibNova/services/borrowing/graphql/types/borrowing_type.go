package types

import (
	"strconv"
	"time"

	"lms/services/borrowing/dto"

	"github.com/graphql-go/graphql"
)

// getBorrowing converts the GraphQL source into a BorrowingResponse DTO.
func getBorrowing(source interface{}) (dto.BorrowingResponse, bool) {
	switch borrowing := source.(type) {
	case dto.BorrowingResponse:
		return borrowing, true
	case *dto.BorrowingResponse:
		if borrowing != nil {
			return *borrowing, true
		}
	}

	return dto.BorrowingResponse{}, false
}

// formatTime converts a time value into an RFC3339 string.
func formatTime(value time.Time) string {
	return value.Format(time.RFC3339)
}

// BorrowingType defines the borrowing information returned by GraphQL.
var BorrowingType = graphql.NewObject(graphql.ObjectConfig{
	Name:        "Borrowing",
	Description: "Represents a book borrowing record.",
	Fields: graphql.Fields{
		"id": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.ID),
			Description: "Unique borrowing record ID.",
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				borrowing, ok := getBorrowing(p.Source)
				if !ok {
					return nil, nil
				}
				return strconv.FormatUint(uint64(borrowing.ID), 10), nil
			},
		},

		"bookId": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.Int),
			Description: "ID of the borrowed book.",
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				borrowing, ok := getBorrowing(p.Source)
				if !ok {
					return nil, nil
				}
				return int(borrowing.BookID), nil
			},
		},

		"memberId": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.Int),
			Description: "ID of the member who borrowed the book.",
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				borrowing, ok := getBorrowing(p.Source)
				if !ok {
					return nil, nil
				}
				return int(borrowing.MemberID), nil
			},
		},

		"borrowDate": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.String),
			Description: "Date when the book was borrowed.",
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				borrowing, ok := getBorrowing(p.Source)
				if !ok {
					return nil, nil
				}
				return formatTime(borrowing.BorrowDate), nil
			},
		},

		"dueDate": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.String),
			Description: "Date when the book should be returned.",
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				borrowing, ok := getBorrowing(p.Source)
				if !ok {
					return nil, nil
				}
				return formatTime(borrowing.DueDate), nil
			},
		},

		"returnDate": &graphql.Field{
			Type:        graphql.String,
			Description: "Actual return date. Null if the book has not been returned.",
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				borrowing, ok := getBorrowing(p.Source)
				if !ok {
					return nil, nil
				}

				if borrowing.ReturnDate == nil {
					return nil, nil
				}

				return formatTime(*borrowing.ReturnDate), nil
			},
		},

		"status": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.String),
			Description: "Current borrowing status: borrowed or returned.",
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				borrowing, ok := getBorrowing(p.Source)
				if !ok {
					return nil, nil
				}
				return borrowing.Status, nil
			},
		},

		"createdAt": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.String),
			Description: "Record creation timestamp.",
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				borrowing, ok := getBorrowing(p.Source)
				if !ok {
					return nil, nil
				}
				return formatTime(borrowing.CreatedAt), nil
			},
		},

		"updatedAt": &graphql.Field{
			Type:        graphql.NewNonNull(graphql.String),
			Description: "Last record update timestamp.",
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				borrowing, ok := getBorrowing(p.Source)
				if !ok {
					return nil, nil
				}
				return formatTime(borrowing.UpdatedAt), nil
			},
		},
	},
})
