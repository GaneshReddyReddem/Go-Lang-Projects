package dto

import (
	"time"

	"lms/services/member/model"
)

// CreateMemberRequest contains the details required to create a member.
type CreateMemberRequest struct {
	Name        string `json:"name"`
	Age         int    `json:"age"`
	Email       string `json:"email"`
	PhoneNumber string `json:"phone_number"`
	Password    string `json:"password"`
}

// UpdateMemberRequest contains the details that Admin can update.
// Password is optional. If it is empty, the existing password remains unchanged.
type UpdateMemberRequest struct {
	Name        string `json:"name"`
	Age         int    `json:"age"`
	Email       string `json:"email"`
	PhoneNumber string `json:"phone_number"`
	Password    string `json:"password,omitempty"`
}

// MemberResponse contains member details returned by REST and GraphQL.
// Password and password hash are intentionally excluded.
type MemberResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Username    string    `json:"username"`
	Age         int       `json:"age"`
	Email       string    `json:"email"`
	PhoneNumber string    `json:"phone_number"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ToMemberResponse converts a database Member model into a safe response DTO.
func ToMemberResponse(member model.Member) MemberResponse {
	return MemberResponse{
		ID:          member.ID,
		Name:        member.Name,
		Username:    member.Username,
		Age:         member.Age,
		Email:       member.Email,
		PhoneNumber: member.PhoneNumber,
		CreatedAt:   member.CreatedAt,
		UpdatedAt:   member.UpdatedAt,
	}
}
