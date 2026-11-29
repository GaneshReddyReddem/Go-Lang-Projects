package dto

import (
	"time"

	"lms/services/borrowing/model"
)

// BorrowRequest contains the details required to borrow a book.
type BorrowRequest struct {
	// ID of the existing book to borrow.
	BookID uint `json:"book_id" binding:"required" example:"1"`

	// ID of the existing member borrowing the book.
	MemberID uint `json:"member_id" binding:"required" example:"2"`
}

// BorrowingResponse contains the borrowing record details.
type BorrowingResponse struct {
	// Unique ID of the borrowing record.
	ID uint `json:"id" example:"1"`

	// ID of the borrowed book.
	BookID uint `json:"book_id" example:"1"`

	// ID of the member who borrowed the book.
	MemberID uint `json:"member_id" example:"2"`

	// Date and time when the book was borrowed.
	BorrowDate time.Time `json:"borrow_date" example:"2026-11-27T10:00:00Z"`

	// Date and time by which the book should be returned.
	DueDate time.Time `json:"due_date" example:"2026-12-11T10:00:00Z"`

	// Actual date and time when the book was returned. Null while borrowed.
	ReturnDate *time.Time `json:"return_date" example:"2026-12-05T10:00:00Z"`

	// Current borrowing status: borrowed or returned.
	Status string `json:"status" enums:"borrowed,returned" example:"borrowed"`

	// Date and time when the borrowing record was created.
	CreatedAt time.Time `json:"created_at" example:"2026-11-27T10:00:00Z"`

	// Date and time when the borrowing record was last updated.
	UpdatedAt time.Time `json:"updated_at" example:"2026-11-27T10:00:00Z"`
}

// BorrowingAPIResponse is the standard response for a single borrowing record.
type BorrowingAPIResponse struct {
	// Indicates whether the request was successful.
	Success bool `json:"success" example:"true"`

	// Message describing the result.
	Message string `json:"message" example:"Book borrowed successfully"`

	// Borrowing record details.
	Data BorrowingResponse `json:"data"`
}

// BorrowingListAPIResponse is the response for a list of borrowing records.
type BorrowingListAPIResponse struct {
	// Indicates whether the request was successful.
	Success bool `json:"success" example:"true"`

	// Message describing the result.
	Message string `json:"message" example:"Borrowing records retrieved successfully"`

	// List of borrowing records.
	Data []BorrowingResponse `json:"data"`

	// Total number of matching borrowing records.
	Total int64 `json:"total" example:"25"`

	// Current page number.
	Page int `json:"page" example:"1"`

	// Total number of available pages.
	TotalPages int `json:"total_pages" example:"3"`

	// Maximum number of records per page.
	Limit int `json:"limit" example:"10"`
}

// ErrorResponse represents an unsuccessful API response.
type ErrorResponse struct {
	// Indicates whether the request was successful.
	Success bool `json:"success" example:"false"`

	// Explains why the request failed.
	Message string `json:"message" example:"Invalid borrowing request"`
}

// ToBorrowingResponse converts a database model into a response DTO.
func ToBorrowingResponse(borrowing model.Borrowing) BorrowingResponse {
	return BorrowingResponse{
		ID:         borrowing.ID,
		BookID:     borrowing.BookID,
		MemberID:   borrowing.MemberID,
		BorrowDate: borrowing.BorrowDate,
		DueDate:    borrowing.DueDate,
		ReturnDate: borrowing.ReturnDate,
		Status:     borrowing.Status,
		CreatedAt:  borrowing.CreatedAt,
		UpdatedAt:  borrowing.UpdatedAt,
	}
}
