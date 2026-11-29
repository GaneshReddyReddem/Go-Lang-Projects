package service

import (
	"errors"
	"fmt"
	"strings"

	"lms/services/member/dto"
	"lms/services/member/model"
	"lms/services/member/repository"
	"lms/shared/validation"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// memberService implements the Member Service business logic.
type memberService struct {
	repository repository.Repository
}

// NewService creates a new Member Service.
func NewService(memberRepository repository.Repository) Service {
	return &memberService{
		repository: memberRepository,
	}
}

// CreateMember validates the request, hashes the password and creates a member.
func (s *memberService) CreateMember(request dto.CreateMemberRequest) (*dto.MemberResponse, error) {
	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	request.PhoneNumber = strings.TrimSpace(request.PhoneNumber)

	// Validate the member's input before accessing the database.
	if err := validation.ValidateRequired("name", request.Name); err != nil {
		return nil, err
	}

	if err := validation.ValidateRequired("password", request.Password); err != nil {
		return nil, err
	}

	if err := validation.ValidateEmail(request.Email); err != nil {
		return nil, err
	}

	if err := validation.ValidatePhone(request.PhoneNumber); err != nil {
		return nil, err
	}

	if err := validation.ValidatePositiveInt("age", request.Age); err != nil {
		return nil, err
	}

	// Generate a bcrypt hash instead of storing the original password.
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(request.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to secure member password: %w", err)
	}

	// The member's name is also used as the login username.
	member := model.Member{
		Name:        request.Name,
		Username:    request.Name,
		Age:         request.Age,
		Email:       request.Email,
		PhoneNumber: request.PhoneNumber,
		Password:    string(hashedPassword),
	}

	if err := s.repository.Create(&member); err != nil {
		return nil, handleDatabaseError(err)
	}

	response := dto.ToMemberResponse(member)
	return &response, nil
}

// GetMember retrieves a member by ID.
func (s *memberService) GetMember(id uint) (*dto.MemberResponse, error) {
	if err := validation.ValidatePositiveInt("member ID", int(id)); err != nil {
		return nil, err
	}

	member, err := s.repository.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("member not found")
		}

		return nil, fmt.Errorf("failed to retrieve member: %w", err)
	}

	response := dto.ToMemberResponse(*member)
	return &response, nil
}

// UpdateMember updates member details and optionally changes the password.
func (s *memberService) UpdateMember(id uint, request dto.UpdateMemberRequest) (*dto.MemberResponse, error) {
	if err := validation.ValidatePositiveInt("member ID", int(id)); err != nil {
		return nil, err
	}

	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	request.PhoneNumber = strings.TrimSpace(request.PhoneNumber)

	// Validate the updated member details.
	if err := validation.ValidateRequired("name", request.Name); err != nil {
		return nil, err
	}

	if err := validation.ValidateEmail(request.Email); err != nil {
		return nil, err
	}

	if err := validation.ValidatePhone(request.PhoneNumber); err != nil {
		return nil, err
	}

	if err := validation.ValidatePositiveInt("age", request.Age); err != nil {
		return nil, err
	}

	// Retrieve the existing member before updating it.
	member, err := s.repository.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("member not found")
		}

		return nil, fmt.Errorf("failed to retrieve member: %w", err)
	}

	// Update the member's profile details.
	member.Name = request.Name
	member.Username = request.Name
	member.Age = request.Age
	member.Email = request.Email
	member.PhoneNumber = request.PhoneNumber

	// Change the password only when Admin provides a new one.
	if request.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword(
			[]byte(request.Password),
			bcrypt.DefaultCost,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to secure member password: %w", err)
		}

		member.Password = string(hashedPassword)
	}

	if err := s.repository.Update(member); err != nil {
		return nil, handleDatabaseError(err)
	}

	response := dto.ToMemberResponse(*member)
	return &response, nil
}

// DeleteMember removes a member by ID.
func (s *memberService) DeleteMember(id uint) error {
	if err := validation.ValidatePositiveInt("member ID", int(id)); err != nil {
		return err
	}

	err := s.repository.Delete(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("member not found")
		}

		return fmt.Errorf("failed to delete member: %w", err)
	}

	return nil
}

// ListMembers validates list options and retrieves matching members.
func (s *memberService) ListMembers(filter repository.Filter) ([]dto.MemberResponse, int64, int, int, error) {
	// Apply the shared pagination defaults and limits.
	page, limit, err := validation.ValidatePagination(filter.Page, filter.Limit)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	// Allow only supported member fields for sorting.
	allowedSortFields := []string{
		"id",
		"name",
		"age",
		"email",
		"phone_number",
		"created_at",
		"updated_at",
	}

	sortBy, err := validation.ValidateSortField(filter.SortBy, allowedSortFields)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	sortOrder, err := validation.ValidateSortOrder(filter.SortOrder)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	// Validate the optional age filter.
	if filter.Age != nil {
		if err := validation.ValidatePositiveInt("age filter", *filter.Age); err != nil {
			return nil, 0, 0, 0, err
		}
	}

	// Prepare the validated repository filter.
	filter.Page = page
	filter.Limit = limit
	filter.Name = strings.TrimSpace(filter.Name)
	filter.Email = strings.TrimSpace(filter.Email)
	filter.PhoneNumber = strings.TrimSpace(filter.PhoneNumber)
	filter.SortBy = sortBy
	filter.SortOrder = sortOrder

	members, total, err := s.repository.List(filter)
	if err != nil {
		return nil, 0, 0, 0, fmt.Errorf("failed to retrieve members: %w", err)
	}

	// Convert database models into safe response DTOs.
	responses := make([]dto.MemberResponse, 0, len(members))

	for _, member := range members {
		responses = append(responses, dto.ToMemberResponse(member))
	}

	return responses, total, page, limit, nil
}

// handleDatabaseError converts common database errors into readable messages.
func handleDatabaseError(err error) error {
	if err == nil {
		return nil
	}

	// PostgreSQL reports duplicate values as unique constraint violations.
	if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
		return errors.New("member name or email already exists")
	}

	return fmt.Errorf("database operation failed: %w", err)
}
