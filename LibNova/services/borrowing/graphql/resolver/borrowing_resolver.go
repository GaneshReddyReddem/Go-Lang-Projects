package resolver

import (
	"context"
	"fmt"
	"strconv"

	"lms/services/borrowing/dto"
	"lms/services/borrowing/repository"
	"lms/services/borrowing/service"

	"github.com/graphql-go/graphql"
)

// BorrowingResolver connects GraphQL operations to the Borrowing Service.
type BorrowingResolver struct {
	borrowingService service.Service
}

// NewBorrowingResolver creates a resolver using the Borrowing Service.
func NewBorrowingResolver(borrowingService service.Service) *BorrowingResolver {
	return &BorrowingResolver{
		borrowingService: borrowingService,
	}
}

// readUint converts a GraphQL ID or integer into a uint value.
func readUint(value interface{}, fieldName string) (uint, error) {
	var parsed uint64
	var err error

	switch value := value.(type) {
	case string:
		parsed, err = strconv.ParseUint(value, 10, 64)
	case int:
		if value < 0 {
			return 0, fmt.Errorf("%s cannot be negative", fieldName)
		}
		parsed = uint64(value)
	case int32:
		if value < 0 {
			return 0, fmt.Errorf("%s cannot be negative", fieldName)
		}
		parsed = uint64(value)
	case int64:
		if value < 0 {
			return 0, fmt.Errorf("%s cannot be negative", fieldName)
		}
		parsed = uint64(value)
	case float64:
		if value < 0 || value != float64(uint64(value)) {
			return 0, fmt.Errorf("%s must be a positive whole number", fieldName)
		}
		parsed = uint64(value)
	default:
		return 0, fmt.Errorf("invalid %s", fieldName)
	}

	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", fieldName, err)
	}

	if uint64(uint(parsed)) != parsed {
		return 0, fmt.Errorf("%s is too large", fieldName)
	}

	return uint(parsed), nil
}

// readInt reads an optional integer from GraphQL arguments.
func readInt(value interface{}, defaultValue int, fieldName string) (int, error) {
	if value == nil {
		return defaultValue, nil
	}

	switch number := value.(type) {
	case int:
		return number, nil
	case int32:
		return int(number), nil
	case int64:
		return int(number), nil
	case float64:
		if number != float64(int(number)) {
			return 0, fmt.Errorf("%s must be a whole number", fieldName)
		}
		return int(number), nil
	default:
		return 0, fmt.Errorf("invalid %s", fieldName)
	}
}

// readString reads an optional string from GraphQL arguments.
func readString(value interface{}, defaultValue string) string {
	if value == nil {
		return defaultValue
	}

	result, ok := value.(string)
	if !ok {
		return defaultValue
	}

	return result
}

// Borrowing retrieves one borrowing record by ID.
func (r *BorrowingResolver) Borrowing(p graphql.ResolveParams) (interface{}, error) {
	id, err := readUint(p.Args["id"], "borrowing ID")
	if err != nil {
		return nil, err
	}

	return r.borrowingService.GetBorrowing(id)
}

// Borrowings retrieves borrowing records with filtering, sorting,
// and pagination.
func (r *BorrowingResolver) Borrowings(p graphql.ResolveParams) (interface{}, error) {
	filter := repository.Filter{
		Page:      1,
		Limit:     10,
		SortBy:    "id",
		SortOrder: "ASC",
	}

	if input, ok := p.Args["filter"].(map[string]interface{}); ok {
		var err error

		if input["bookId"] != nil {
			filter.BookID, err = readUint(input["bookId"], "book ID")
			if err != nil {
				return nil, err
			}
		}

		if input["memberId"] != nil {
			filter.MemberID, err = readUint(input["memberId"], "member ID")
			if err != nil {
				return nil, err
			}
		}

		filter.Status = readString(input["status"], "")
		filter.SortBy = readString(input["sortBy"], "id")
		filter.SortOrder = readString(input["sortOrder"], "ASC")

		filter.Page, err = readInt(input["page"], 1, "page")
		if err != nil {
			return nil, err
		}

		filter.Limit, err = readInt(input["limit"], 10, "limit")
		if err != nil {
			return nil, err
		}
	}

	records, total, page, totalPages, err := r.borrowingService.ListBorrowings(filter)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"success":    true,
		"message":    "Borrowing records retrieved successfully",
		"data":       records,
		"total":      int(total),
		"page":       page,
		"totalPages": totalPages,
		"limit":      filter.Limit,
	}, nil
}

// BorrowBook creates a borrowing record and updates book availability.
// The request context preserves the incoming Correlation ID.
func (r *BorrowingResolver) BorrowBook(p graphql.ResolveParams) (interface{}, error) {
	input, ok := p.Args["input"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid borrowing input")
	}

	bookID, err := readUint(input["bookId"], "book ID")
	if err != nil {
		return nil, err
	}

	memberID, err := readUint(input["memberId"], "member ID")
	if err != nil {
		return nil, err
	}

	request := dto.BorrowRequest{
		BookID:   bookID,
		MemberID: memberID,
	}

	borrowing, err := r.borrowingService.BorrowBook(p.Context, request)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"success": true,
		"message": "Book borrowed successfully",
		"data":    borrowing,
	}, nil
}

// ReturnBook returns a borrowed book and updates book availability.
// The request context preserves the incoming Correlation ID.
func (r *BorrowingResolver) ReturnBook(p graphql.ResolveParams) (interface{}, error) {
	id, err := readUint(p.Args["id"], "borrowing ID")
	if err != nil {
		return nil, err
	}

	borrowing, err := r.borrowingService.ReturnBook(p.Context, id)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"success": true,
		"message": "Book returned successfully",
		"data":    borrowing,
	}, nil
}

// DeleteBorrowing deletes an eligible borrowing record.
func (r *BorrowingResolver) DeleteBorrowing(p graphql.ResolveParams) (interface{}, error) {
	id, err := readUint(p.Args["id"], "borrowing ID")
	if err != nil {
		return nil, err
	}

	err = r.borrowingService.DeleteBorrowing(id)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"success": true,
		"message": "Borrowing record deleted successfully",
		"data":    nil,
	}, nil
}

// Ensure the resolver uses the request context supplied by GraphQL.
var _ context.Context
