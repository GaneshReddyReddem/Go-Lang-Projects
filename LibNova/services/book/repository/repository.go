package repository

import "lms/services/book/model"

// Filter contains the filters and pagination options for book listing.
type Filter struct {
	Page      int
	Limit     int
	Title     string
	Author    string
	Category  string
	SortBy    string
	SortOrder string
}

// Repository defines the database operations for books.
type Repository interface {
	Create(book *model.Book) error
	GetByID(id uint) (*model.Book, error)
	Update(book *model.Book) error
	Delete(id uint) error
	List(filter Filter) ([]model.Book, int64, error)
	// DecreaseAvailableCopies reduces available copies by one.
	DecreaseAvailableCopies(id uint) error

	// IncreaseAvailableCopies increases available copies by one.
	IncreaseAvailableCopies(id uint) error
}
