package resolver

import (
	"fmt"
	"math"
	"strconv"

	"lms/services/book/dto"
	"lms/services/book/repository"
	"lms/services/book/service"

	"github.com/graphql-go/graphql"
)

// BookResolver handles all Book GraphQL queries and mutations.
type BookResolver struct {
	bookService service.Service
}

// NewBookResolver creates a Book GraphQL resolver.
func NewBookResolver(bookService service.Service) *BookResolver {
	return &BookResolver{
		bookService: bookService,
	}
}

// GetBook retrieves one book using its ID.
func (r *BookResolver) GetBook(params graphql.ResolveParams) (interface{}, error) {
	id, err := parseBookID(params.Args["id"])
	if err != nil {
		return nil, err
	}

	return r.bookService.GetBook(id)
}

// ListBooks retrieves books with filtering, sorting, and pagination.
func (r *BookResolver) ListBooks(params graphql.ResolveParams) (interface{}, error) {
	filter := repository.Filter{
		Title:     getStringArg(params, "title"),
		Author:    getStringArg(params, "author"),
		Category:  getStringArg(params, "category"),
		SortBy:    getStringArg(params, "sort_by"),
		SortOrder: getStringArg(params, "sort_order"),
	}

	if value, ok := params.Args["page"].(int); ok {
		filter.Page = value
	}

	if value, ok := params.Args["limit"].(int); ok {
		filter.Limit = value
	}

	books, total, page, limit, err := r.bookService.ListBooks(filter)
	if err != nil {
		return nil, err
	}

	totalPages := 0
	if limit > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	}

	return map[string]interface{}{
		"books":         books,
		"total_records": total,
		"current_page":  page,
		"page_size":     limit,
		"total_pages":   totalPages,
	}, nil
}

// CreateBook creates a book through the existing Book Service.
func (r *BookResolver) CreateBook(params graphql.ResolveParams) (interface{}, error) {
	request := dto.CreateBookRequest{
		Title:       getStringArg(params, "title"),
		Author:      getStringArg(params, "author"),
		ISBN:        getStringArg(params, "isbn"),
		Category:    getStringArg(params, "category"),
		Publisher:   getStringArg(params, "publisher"),
		TotalCopies: getIntArg(params, "total_copies"),
		Description: getStringArg(params, "description"),
	}

	return r.bookService.CreateBook(request)
}

// UpdateBook updates a book through the existing Book Service.
func (r *BookResolver) UpdateBook(params graphql.ResolveParams) (interface{}, error) {
	id, err := parseBookID(params.Args["id"])
	if err != nil {
		return nil, err
	}

	request := dto.UpdateBookRequest{
		Title:       getStringArg(params, "title"),
		Author:      getStringArg(params, "author"),
		ISBN:        getStringArg(params, "isbn"),
		Category:    getStringArg(params, "category"),
		Publisher:   getStringArg(params, "publisher"),
		TotalCopies: getIntArg(params, "total_copies"),
		Description: getStringArg(params, "description"),
	}

	return r.bookService.UpdateBook(id, request)
}

// DeleteBook deletes a book through the existing Book Service.
func (r *BookResolver) DeleteBook(params graphql.ResolveParams) (interface{}, error) {
	id, err := parseBookID(params.Args["id"])
	if err != nil {
		return false, err
	}

	if err := r.bookService.DeleteBook(id); err != nil {
		return false, err
	}

	return true, nil
}

// parseBookID validates and converts a GraphQL ID into uint.
func parseBookID(value interface{}) (uint, error) {
	idValue := fmt.Sprint(value)

	id, err := strconv.ParseUint(idValue, 10, 64)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("valid book ID is required")
	}

	return uint(id), nil
}

// getStringArg safely reads an optional string argument.
func getStringArg(params graphql.ResolveParams, name string) string {
	value, ok := params.Args[name].(string)
	if !ok {
		return ""
	}

	return value
}

// getIntArg safely reads an integer argument.
func getIntArg(params graphql.ResolveParams, name string) int {
	value, ok := params.Args[name].(int)
	if !ok {
		return 0
	}

	return value
}
