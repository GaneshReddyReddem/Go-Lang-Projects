package service

import (
	"lms/services/book/dto"
	"lms/services/book/repository"
)

// Service defines the business operations for books.
type Service interface {
	CreateBook(request dto.CreateBookRequest) (*dto.BookResponse, error)
	GetBook(id uint) (*dto.BookResponse, error)
	UpdateBook(id uint, request dto.UpdateBookRequest) (*dto.BookResponse, error)
	DeleteBook(id uint) error
	ListBooks(filter repository.Filter) ([]dto.BookResponse, int64, int, int, error)
	// DecreaseAvailableCopies reduces the available copies when a book is borrowed.
	DecreaseAvailableCopies(id uint) error

	// IncreaseAvailableCopies increases the available copies when a book is returned.
	IncreaseAvailableCopies(id uint) error
}
