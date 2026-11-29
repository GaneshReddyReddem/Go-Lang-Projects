package repository

import "lms/services/member/model"

// Filter contains the filtering, sorting and pagination options for members.
type Filter struct {
	Page        int
	Limit       int
	Name        string
	Age         *int
	Email       string
	PhoneNumber string
	SortBy      string
	SortOrder   string
}

// Repository defines the database operations supported by Member Service.
type Repository interface {
	// Create saves a new member in the database.
	Create(member *model.Member) error

	// GetByID retrieves a member using its ID.
	GetByID(id uint) (*model.Member, error)

	// Update modifies an existing member.
	Update(member *model.Member) error

	// Delete removes a member using its ID.
	Delete(id uint) error

	// List retrieves members with filtering, sorting and pagination.
	List(filter Filter) ([]model.Member, int64, error)
}
