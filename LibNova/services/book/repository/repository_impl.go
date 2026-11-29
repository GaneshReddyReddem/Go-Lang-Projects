package repository

import (
	"fmt"

	"lms/services/book/model"

	"gorm.io/gorm"
)

// bookRepository implements book database operations.
type bookRepository struct {
	db *gorm.DB
}

// NewRepository creates a new book repository.
func NewRepository(db *gorm.DB) Repository {
	return &bookRepository{db: db}
}

// Create saves a new book in the database.
func (r *bookRepository) Create(book *model.Book) error {
	return r.db.Create(book).Error
}

// GetByID finds a book using its ID.
func (r *bookRepository) GetByID(id uint) (*model.Book, error) {
	var book model.Book

	err := r.db.First(&book, id).Error
	if err != nil {
		return nil, err
	}

	return &book, nil
}

// Update saves the updated book information.
func (r *bookRepository) Update(book *model.Book) error {
	return r.db.Save(book).Error
}

// Delete removes a book using its ID.
func (r *bookRepository) Delete(id uint) error {
	result := r.db.Delete(&model.Book{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// List returns books with filtering, sorting, and pagination.
func (r *bookRepository) List(filter Filter) ([]model.Book, int64, error) {
	var books []model.Book
	var total int64

	query := r.db.Model(&model.Book{})

	// Apply title, author, and category filters when provided.
	if filter.Title != "" {
		query = query.Where("title ILIKE ?", "%"+filter.Title+"%")
	}

	if filter.Author != "" {
		query = query.Where("author ILIKE ?", "%"+filter.Author+"%")
	}

	if filter.Category != "" {
		query = query.Where("category ILIKE ?", "%"+filter.Category+"%")
	}

	// Count matching books before applying pagination.
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Allow only known database columns for sorting.
	sortColumns := map[string]string{
		"title":      "title",
		"author":     "author",
		"category":   "category",
		"created_at": "created_at",
	}

	sortColumn, ok := sortColumns[filter.SortBy]
	if !ok {
		sortColumn = "title"
	}

	sortOrder := filter.SortOrder
	if sortOrder != "desc" {
		sortOrder = "asc"
	}

	// Apply sorting and pagination.
	offset := (filter.Page - 1) * filter.Limit

	err := query.
		Order(fmt.Sprintf("%s %s", sortColumn, sortOrder)).
		Limit(filter.Limit).
		Offset(offset).
		Find(&books).Error

	if err != nil {
		return nil, 0, err
	}

	return books, total, nil
}

// DecreaseAvailableCopies reduces availability only when a copy exists.
func (r *bookRepository) DecreaseAvailableCopies(id uint) error {
	result := r.db.Model(&model.Book{}).
		Where("id = ? AND available_copies > 0", id).
		UpdateColumn("available_copies", gorm.Expr("available_copies - ?", 1))

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		var count int64

		if err := r.db.Model(&model.Book{}).
			Where("id = ?", id).Count(&count).Error; err != nil {
			return err
		}

		if count == 0 {
			return fmt.Errorf("book not found")
		}

		return fmt.Errorf("no available copies for this book")
	}

	return nil
}

// IncreaseAvailableCopies increases availability without exceeding total copies.
func (r *bookRepository) IncreaseAvailableCopies(id uint) error {
	result := r.db.Model(&model.Book{}).
		Where("id = ? AND available_copies < total_copies", id).
		UpdateColumn("available_copies", gorm.Expr("available_copies + ?", 1))

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		var count int64

		if err := r.db.Model(&model.Book{}).
			Where("id = ?", id).Count(&count).Error; err != nil {
			return err
		}

		if count == 0 {
			return fmt.Errorf("book not found")
		}

		return fmt.Errorf("all copies are already available")
	}

	return nil
}
