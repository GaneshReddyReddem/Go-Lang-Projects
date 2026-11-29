package service

import (
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"lms/services/member/dto"
	"lms/services/member/repository"
)

// VerifyCredentials checks a Member's username and password.
func (s *memberService) VerifyCredentials(
	request dto.CredentialVerificationRequest,
) (*dto.CredentialVerificationResponse, error) {

	// Remove unnecessary spaces from the username.
	username := strings.TrimSpace(request.Username)

	// Validate the supplied credentials.
	if username == "" || request.Password == "" {
		return nil, errors.New("username and password are required")
	}

	// Search for Members matching the username.
	filter := repository.Filter{
		Page:  1,
		Limit: 100,
		Name:  username,
	}

	members, _, err := s.repository.List(filter)
	if err != nil {
		return nil, errors.New("could not retrieve Member details")
	}

	// Find the exact username because the repository uses partial matching.
	for _, member := range members {
		if !strings.EqualFold(member.Username, username) {
			continue
		}

		// Compare the submitted password with the stored bcrypt hash.
		err := bcrypt.CompareHashAndPassword(
			[]byte(member.Password),
			[]byte(request.Password),
		)

		if err != nil {
			return nil, errors.New("invalid username or password")
		}

		// Return only safe Member information.
		return &dto.CredentialVerificationResponse{
			Success: true,
			Message: "Credentials verified successfully",
			Data: &dto.CredentialMemberResponse{
				ID:       member.ID,
				Username: member.Username,
			},
		}, nil
	}

	return nil, errors.New("invalid username or password")
}
