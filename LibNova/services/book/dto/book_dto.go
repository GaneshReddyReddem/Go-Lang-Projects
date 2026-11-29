package dto

// CreateBookRequest contains the fields required to create a book.
type CreateBookRequest struct {
	// Title is required and cannot be empty.
	Title string `json:"title" binding:"required" example:"Learning Go"`

	// Author is required and cannot be empty.
	Author string `json:"author" binding:"required" example:"John Smith"`

	// ISBN is required and must be unique.
	ISBN string `json:"isbn" binding:"required" example:"9781234567890"`

	// Category is required and cannot be empty.
	Category string `json:"category" binding:"required" example:"Programming"`

	// Publisher is optional.
	Publisher string `json:"publisher" example:"Tech Publications"`

	// TotalCopies is required and must be greater than zero.
	TotalCopies int `json:"total_copies" binding:"required,gt=0" example:"10"`

	// Description is optional.
	Description string `json:"description" example:"A beginner-friendly Go programming book"`
}

// UpdateBookRequest contains the fields required to update a book.
type UpdateBookRequest struct {
	// Title is required and cannot be empty.
	Title string `json:"title" binding:"required" example:"Learning Go"`

	// Author is required and cannot be empty.
	Author string `json:"author" binding:"required" example:"John Smith"`

	// ISBN is required and must be unique across other books.
	ISBN string `json:"isbn" binding:"required" example:"9781234567890"`

	// Category is required and cannot be empty.
	Category string `json:"category" binding:"required" example:"Programming"`

	// Publisher is optional.
	Publisher string `json:"publisher" example:"Tech Publications"`

	// TotalCopies is required and must be greater than zero.
	TotalCopies int `json:"total_copies" binding:"required,gt=0" example:"10"`

	// Description is optional.
	Description string `json:"description" example:"An updated book description"`
}

// BookResponse contains the fields returned for a book.
type BookResponse struct {
	// ID is the unique database ID of the book.
	ID uint `json:"id" example:"1"`

	// Title is the title of the book.
	Title string `json:"title" example:"Learning Go"`

	// Author is the author's name.
	Author string `json:"author" example:"John Smith"`

	// ISBN is the unique ISBN of the book.
	ISBN string `json:"isbn" example:"9781234567890"`

	// Category is the category of the book.
	Category string `json:"category" example:"Programming"`

	// Publisher is the publisher's name.
	Publisher string `json:"publisher" example:"Tech Publications"`

	// TotalCopies is the total number of copies owned.
	TotalCopies int `json:"total_copies" example:"10"`

	// AvailableCopies is the number of copies currently available.
	AvailableCopies int `json:"available_copies" example:"8"`

	// Description provides additional information about the book.
	Description string `json:"description" example:"A beginner-friendly Go programming book"`
}

// PaginationResponse contains pagination information.
type PaginationResponse struct {
	// TotalRecords is the total number of matching books.
	TotalRecords int64 `json:"total_records" example:"25"`

	// CurrentPage is the current page number.
	CurrentPage int `json:"current_page" example:"1"`

	// PageSize is the number of records returned per page.
	PageSize int `json:"page_size" example:"10"`

	// TotalPages is the total number of available pages.
	TotalPages int `json:"total_pages" example:"3"`
}

// BookAPIResponse is the standard response for a single book.
type BookAPIResponse struct {
	// Success indicates whether the request succeeded.
	Success bool `json:"success" example:"true"`

	// Message describes the result of the operation.
	Message string `json:"message" example:"Book retrieved successfully"`

	// Data contains the requested book.
	Data BookResponse `json:"data"`
}

// BookListAPIResponse is the standard response for a book list.
type BookListAPIResponse struct {
	// Success indicates whether the request succeeded.
	Success bool `json:"success" example:"true"`

	// Message describes the result of the operation.
	Message string `json:"message" example:"Books retrieved successfully"`

	// Data contains the list of books.
	Data []BookResponse `json:"data"`

	// Pagination contains the pagination details.
	Pagination PaginationResponse `json:"pagination"`
}

// MessageAPIResponse is the standard response for operations without returned book data.
type MessageAPIResponse struct {
	// Success indicates whether the request succeeded.
	Success bool `json:"success" example:"true"`

	// Message describes the result of the operation.
	Message string `json:"message" example:"Book deleted successfully"`
}

// ErrorResponse describes an API error response.
type ErrorResponse struct {
	// Success indicates whether the request succeeded.
	Success bool `json:"success" example:"false"`

	// Message contains the reason for the failure.
	Message string `json:"message" example:"Book not found"`
}
