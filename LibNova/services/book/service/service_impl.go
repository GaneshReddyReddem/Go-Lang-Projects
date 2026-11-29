package service

import (
	"fmt"
	"strings"

	"lms/services/book/dto"
	"lms/services/book/model"
	"lms/services/book/repository"
	"lms/shared/validation"

	"gorm.io/gorm"
)

// bookService contains the business logic for books.
type bookService struct {
	repository repository.Repository
}

// NewService creates the Book Service.
func NewService(repository repository.Repository) Service {
	return &bookService{
		repository: repository,
	}
}

// validateBookDetails checks the required book information before database access.
func validateBookDetails(
	title string,
	author string,
	isbn string,
	category string,
	totalCopies int,
) error {
	if err := validation.ValidateRequired("title", title); err != nil {
		return err
	}

	if err := validation.ValidateRequired("author", author); err != nil {
		return err
	}

	if err := validation.ValidateRequired("ISBN", isbn); err != nil {
		return err
	}

	if err := validation.ValidateRequired("category", category); err != nil {
		return err
	}

	if err := validation.ValidatePositiveInt("total copies", totalCopies); err != nil {
		return err
	}

	return nil
}

// toBookResponse converts a database model into a response DTO.
func toBookResponse(book *model.Book) *dto.BookResponse {
	return &dto.BookResponse{
		ID:              book.ID,
		Title:           book.Title,
		Author:          book.Author,
		ISBN:            book.ISBN,
		Category:        book.Category,
		Publisher:       book.Publisher,
		TotalCopies:     book.TotalCopies,
		AvailableCopies: book.AvailableCopies,
		Description:     book.Description,
	}
}

// isDuplicateISBN checks whether PostgreSQL reports a unique ISBN violation.
func isDuplicateISBN(err error) bool {
	message := strings.ToLower(err.Error())

	return strings.Contains(message, "duplicate key") ||
		strings.Contains(message, "unique constraint")
}

// CreateBook validates and saves a new book.
func (s *bookService) CreateBook(request dto.CreateBookRequest) (*dto.BookResponse, error) {
	// Validate all required fields before accessing the database.
	if err := validateBookDetails(
		request.Title,
		request.Author,
		request.ISBN,
		request.Category,
		request.TotalCopies,
	); err != nil {
		return nil, err
	}

	book := &model.Book{
		Title:           strings.TrimSpace(request.Title),
		Author:          strings.TrimSpace(request.Author),
		ISBN:            strings.TrimSpace(request.ISBN),
		Category:        strings.TrimSpace(request.Category),
		Publisher:       strings.TrimSpace(request.Publisher),
		TotalCopies:     request.TotalCopies,
		AvailableCopies: request.TotalCopies,
		Description:     strings.TrimSpace(request.Description),
	}

	if err := s.repository.Create(book); err != nil {
		if isDuplicateISBN(err) {
			return nil, fmt.Errorf("ISBN already exists")
		}

		return nil, fmt.Errorf("failed to create book: %w", err)
	}

	return toBookResponse(book), nil
}

// GetBook returns a book using its ID.
func (s *bookService) GetBook(id uint) (*dto.BookResponse, error) {
	if err := validation.ValidatePositiveInt("book ID", int(id)); err != nil {
		return nil, err
	}

	book, err := s.repository.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("book not found")
		}

		return nil, fmt.Errorf("failed to get book: %w", err)
	}

	return toBookResponse(book), nil
}

// UpdateBook validates and updates an existing book.
func (s *bookService) UpdateBook(id uint, request dto.UpdateBookRequest) (*dto.BookResponse, error) {
	if err := validation.ValidatePositiveInt("book ID", int(id)); err != nil {
		return nil, err
	}

	if err := validateBookDetails(
		request.Title,
		request.Author,
		request.ISBN,
		request.Category,
		request.TotalCopies,
	); err != nil {
		return nil, err
	}

	// Find the existing book before updating it.
	book, err := s.repository.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("book not found")
		}

		return nil, fmt.Errorf("failed to get book for update: %w", err)
	}

	// Do not allow the total copies to become less than borrowed copies.
	borrowedCopies := book.TotalCopies - book.AvailableCopies

	if request.TotalCopies < borrowedCopies {
		return nil, fmt.Errorf(
			"total copies cannot be less than borrowed copies (%d)",
			borrowedCopies,
		)
	}

	book.Title = strings.TrimSpace(request.Title)
	book.Author = strings.TrimSpace(request.Author)
	book.ISBN = strings.TrimSpace(request.ISBN)
	book.Category = strings.TrimSpace(request.Category)
	book.Publisher = strings.TrimSpace(request.Publisher)
	book.TotalCopies = request.TotalCopies
	book.AvailableCopies = request.TotalCopies - borrowedCopies
	book.Description = strings.TrimSpace(request.Description)

	if err := s.repository.Update(book); err != nil {
		if isDuplicateISBN(err) {
			return nil, fmt.Errorf("ISBN already exists")
		}

		return nil, fmt.Errorf("failed to update book: %w", err)
	}

	return toBookResponse(book), nil
}

// DeleteBook removes a book using its ID.
func (s *bookService) DeleteBook(id uint) error {
	if err := validation.ValidatePositiveInt("book ID", int(id)); err != nil {
		return err
	}

	if err := s.repository.Delete(id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("book not found")
		}

		return fmt.Errorf("failed to delete book: %w", err)
	}

	return nil
}

// ListBooks returns books with optional filtering, sorting, and pagination.
func (s *bookService) ListBooks(
	filter repository.Filter,
) ([]dto.BookResponse, int64, int, int, error) {
	// Apply default pagination and validate supplied values.
	page, limit, err := validation.ValidatePagination(filter.Page, filter.Limit)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	// Allow sorting only by these book fields.
	allowedFields := []string{
		"title",
		"author",
		"category",
		"created_at",
	}

	sortBy, err := validation.ValidateSortField(filter.SortBy, allowedFields)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	// Use title ascending when the user does not provide sorting.
	if sortBy == "" {
		sortBy = "title"
	}

	sortOrder, err := validation.ValidateSortOrder(filter.SortOrder)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	// Pass normalized values to the repository.
	filter.Page = page
	filter.Limit = limit
	filter.SortBy = sortBy
	filter.SortOrder = strings.ToLower(sortOrder)

	books, total, err := s.repository.List(filter)
	if err != nil {
		return nil, 0, 0, 0, fmt.Errorf("failed to list books: %w", err)
	}

	// Convert database models into response DTOs.
	responses := make([]dto.BookResponse, 0, len(books))

	for i := range books {
		responses = append(responses, *toBookResponse(&books[i]))
	}

	return responses, total, page, limit, nil
}

// DecreaseAvailableCopies reduces the available copies of a book.
func (s *bookService) DecreaseAvailableCopies(id uint) error {
	if id == 0 {
		return fmt.Errorf("book ID must be greater than zero")
	}

	return s.repository.DecreaseAvailableCopies(id)
}

// IncreaseAvailableCopies increases the available copies of a book.
func (s *bookService) IncreaseAvailableCopies(id uint) error {
	if id == 0 {
		return fmt.Errorf("book ID must be greater than zero")
	}

	return s.repository.IncreaseAvailableCopies(id)
}
