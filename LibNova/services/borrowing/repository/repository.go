package repository

import "lms/services/borrowing/model"

// Filter contains the filtering, sorting, and pagination options.
type Filter struct {
	Page      int
	Limit     int
	BookID    uint
	MemberID  uint
	Status    string
	SortBy    string
	SortOrder string
}

// Repository defines the database operations for borrowing records.
type Repository interface {
	// Create saves a new borrowing record.
	Create(borrowing *model.Borrowing) error

	// GetByID retrieves a borrowing record using its ID.
	GetByID(id uint) (*model.Borrowing, error)

	// Update saves changes to an existing borrowing record.
	Update(borrowing *model.Borrowing) error

	// Delete removes a borrowing record.
	Delete(id uint) error

	// List retrieves borrowing records with filters and pagination.
	List(filter Filter) ([]model.Borrowing, int64, error)

	// CountActiveByMember counts active borrowings for a member.
	CountActiveByMember(memberID uint) (int64, error)
}
