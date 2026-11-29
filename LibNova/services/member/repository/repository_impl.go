package repository

import (
	"fmt"
	"strings"

	"lms/services/member/model"

	"gorm.io/gorm"
)

// memberRepository implements the Repository interface using GORM.
type memberRepository struct {
	db *gorm.DB
}

// NewRepository creates a new Member Repository.
func NewRepository(db *gorm.DB) Repository {
	return &memberRepository{
		db: db,
	}
}

// Create saves a new member in the database.
func (r *memberRepository) Create(member *model.Member) error {
	return r.db.Create(member).Error
}

// GetByID retrieves a member using its ID.
func (r *memberRepository) GetByID(id uint) (*model.Member, error) {
	var member model.Member

	err := r.db.First(&member, id).Error
	if err != nil {
		return nil, err
	}

	return &member, nil
}

// Update modifies an existing member.
func (r *memberRepository) Update(member *model.Member) error {
	result := r.db.Model(&model.Member{}).
		Where("id = ?", member.ID).
		Updates(map[string]interface{}{
			"name":         member.Name,
			"username":     member.Username,
			"age":          member.Age,
			"email":        member.Email,
			"phone_number": member.PhoneNumber,
			"password":     member.Password,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// Delete removes a member using its ID.
func (r *memberRepository) Delete(id uint) error {
	result := r.db.Delete(&model.Member{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// List retrieves members with combined filtering, sorting and pagination.
func (r *memberRepository) List(filter Filter) ([]model.Member, int64, error) {
	var members []model.Member
	var total int64

	query := r.db.Model(&model.Member{})

	// Apply the name filter.
	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}

	// Apply the age filter when an age is provided.
	if filter.Age != nil {
		query = query.Where("age = ?", *filter.Age)
	}

	// Apply the email filter.
	if filter.Email != "" {
		query = query.Where("email ILIKE ?", "%"+filter.Email+"%")
	}

	// Apply the phone number filter.
	if filter.PhoneNumber != "" {
		query = query.Where("phone_number ILIKE ?", "%"+filter.PhoneNumber+"%")
	}

	// Count matching records before applying pagination.
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Allow only known database columns for sorting.
	allowedSortFields := map[string]bool{
		"id":           true,
		"name":         true,
		"age":          true,
		"email":        true,
		"phone_number": true,
		"created_at":   true,
		"updated_at":   true,
	}

	sortBy := strings.ToLower(filter.SortBy)
	if !allowedSortFields[sortBy] {
		sortBy = "name"
	}

	sortOrder := strings.ToUpper(filter.SortOrder)
	if sortOrder != "ASC" && sortOrder != "DESC" {
		sortOrder = "ASC"
	}

	// Apply sorting.
	query = query.Order(fmt.Sprintf("%s %s", sortBy, sortOrder))

	// Apply pagination.
	offset := (filter.Page - 1) * filter.Limit

	err := query.
		Offset(offset).
		Limit(filter.Limit).
		Find(&members).Error

	if err != nil {
		return nil, 0, err
	}

	return members, total, nil
}
