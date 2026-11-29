package service

import (
	"context"

	"lms/services/auth/dto"
)

// Service defines the authentication operations.
type Service interface {
	// Login verifies Admin or Member credentials and returns a JWT.
	Login(ctx context.Context, request dto.LoginRequest) (*dto.LoginResponse, error)
}
