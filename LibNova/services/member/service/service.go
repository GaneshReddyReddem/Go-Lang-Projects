package service

import (
	"lms/services/member/dto"
	"lms/services/member/repository"
)

// Service defines all Member Service operations.
type Service interface {
	// CreateMember creates a new Member account.
	CreateMember(request dto.CreateMemberRequest) (*dto.MemberResponse, error)

	// GetMember retrieves a Member using their ID.
	GetMember(id uint) (*dto.MemberResponse, error)

	// UpdateMember updates an existing Member account.
	UpdateMember(id uint, request dto.UpdateMemberRequest) (*dto.MemberResponse, error)

	// DeleteMember deletes a Member account.
	DeleteMember(id uint) error

	// ListMembers retrieves Members using filters, sorting, and pagination.
	ListMembers(filter repository.Filter) ([]dto.MemberResponse, int64, int, int, error)

	// VerifyCredentials checks a Member's username and password.
	VerifyCredentials(request dto.CredentialVerificationRequest) (*dto.CredentialVerificationResponse, error)
}
