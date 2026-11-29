package service

import (
	"context"

	"lms/services/borrowing/dto"
	"lms/services/borrowing/repository"
)

// Service defines the business operations for borrowing records.
type Service interface {
	// BorrowBook creates a borrowing record and decreases book availability.
	BorrowBook(ctx context.Context, request dto.BorrowRequest) (*dto.BorrowingResponse, error)

	// ReturnBook returns a borrowed book and increases book availability.
	ReturnBook(ctx context.Context, id uint) (*dto.BorrowingResponse, error)

	// GetBorrowing retrieves one borrowing record.
	GetBorrowing(id uint) (*dto.BorrowingResponse, error)

	// DeleteBorrowing deletes a borrowing record.
	DeleteBorrowing(id uint) error

	// ListBorrowings retrieves borrowing records with filtering and pagination.
	ListBorrowings(filter repository.Filter) ([]dto.BorrowingResponse, int64, int, int, error)
}
