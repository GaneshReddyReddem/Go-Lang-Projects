package repository

import (
	"fmt"

	"lms/services/borrowing/model"

	"gorm.io/gorm"
)

// repositoryImpl implements the Borrowing Repository interface.
type repositoryImpl struct {
	db *gorm.DB
}

// NewRepository creates a new Borrowing Repository.
func NewRepository(db *gorm.DB) Repository {
	return &repositoryImpl{
		db: db,
	}
}

// Create inserts a new borrowing record into the database.
func (r *repositoryImpl) Create(borrowing *model.Borrowing) error {
	return r.db.Create(borrowing).Error
}

// GetByID retrieves a borrowing record using its ID.
func (r *repositoryImpl) GetByID(id uint) (*model.Borrowing, error) {
	var borrowing model.Borrowing

	if err := r.db.First(&borrowing, id).Error; err != nil {
		return nil, err
	}

	return &borrowing, nil
}

// Update saves changes to an existing borrowing record.
func (r *repositoryImpl) Update(borrowing *model.Borrowing) error {
	result := r.db.Save(borrowing)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("borrowing record not found")
	}

	return nil
}

// Delete removes a borrowing record using its ID.
func (r *repositoryImpl) Delete(id uint) error {
	result := r.db.Delete(&model.Borrowing{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("borrowing record not found")
	}

	return nil
}

// List retrieves borrowing records with filtering, sorting, and pagination.
func (r *repositoryImpl) List(filter Filter) ([]model.Borrowing, int64, error) {
	var borrowings []model.Borrowing
	var totalRecords int64

	query := r.db.Model(&model.Borrowing{})

	// Apply the Book ID filter when provided.
	if filter.BookID > 0 {
		query = query.Where("book_id = ?", filter.BookID)
	}

	// Apply the Member ID filter when provided.
	if filter.MemberID > 0 {
		query = query.Where("member_id = ?", filter.MemberID)
	}

	// Apply the borrowing status filter when provided.
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	// Count matching records before applying pagination.
	if err := query.Count(&totalRecords).Error; err != nil {
		return nil, 0, err
	}

	// Use default sorting when no sort field is provided.
	sortBy := filter.SortBy
	if sortBy == "" {
		sortBy = "id"
	}

	sortOrder := filter.SortOrder
	if sortOrder == "" {
		sortOrder = "ASC"
	}

	// Apply sorting and pagination.
	query = query.Order(sortBy + " " + sortOrder)

	offset := (filter.Page - 1) * filter.Limit

	if err := query.
		Offset(offset).
		Limit(filter.Limit).
		Find(&borrowings).Error; err != nil {
		return nil, 0, err
	}

	return borrowings, totalRecords, nil
}

// CountActiveByMember counts borrowing records that are still active.
func (r *repositoryImpl) CountActiveByMember(memberID uint) (int64, error) {
	var count int64

	err := r.db.Model(&model.Borrowing{}).
		Where("member_id = ? AND status = ?", memberID, "borrowed").
		Count(&count).Error

	return count, err
}
