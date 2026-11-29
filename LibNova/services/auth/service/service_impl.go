package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"lms/services/auth/dto"
	"lms/shared/discovery"
	"lms/shared/httpclient"
)

// serviceImpl contains the dependencies required for authentication.
type serviceImpl struct {
	adminUsername string
	adminPassword string
	jwtSecret     string
	tokenDuration time.Duration
	httpClient    httpclient.Client
	discovery     discovery.Client
	logger        *slog.Logger
}

// memberCredentialsRequest contains the Member login credentials.
type memberCredentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// memberVerificationResponse contains the result returned by Member Service.
type memberVerificationResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		ID       uint   `json:"id"`
		Username string `json:"username"`
	} `json:"data"`
}

// tokenClaims contains the information stored inside a JWT.
type tokenClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// NewService creates the Auth Service with its required dependencies.
func NewService(
	adminUsername string,
	adminPassword string,
	jwtSecret string,
	tokenDuration time.Duration,
	client httpclient.Client,
	discoveryClient discovery.Client,
	appLogger *slog.Logger,
) Service {
	return &serviceImpl{
		adminUsername: adminUsername,
		adminPassword: adminPassword,
		jwtSecret:     jwtSecret,
		tokenDuration: tokenDuration,
		httpClient:    client,
		discovery:     discoveryClient,
		logger:        appLogger,
	}
}

// Login verifies Admin or Member credentials and generates a JWT.
func (s *serviceImpl) Login(
	ctx context.Context,
	request dto.LoginRequest,
) (*dto.LoginResponse, error) {

	// Remove unnecessary spaces from the username.
	username := strings.TrimSpace(request.Username)

	// Reject empty login details.
	if username == "" || request.Password == "" {
		return nil, errors.New("username and password are required")
	}

	// Check whether the login belongs to the predefined Admin.
	if username == s.adminUsername && request.Password == s.adminPassword {
		return s.generateToken(0, username, "admin")
	}

	// Verify Member credentials through Member Service.
	memberID, memberUsername, err := s.verifyMember(ctx, username, request.Password)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	return s.generateToken(memberID, memberUsername, "member")
}

// verifyMember asks Member Service to verify the supplied credentials.
func (s *serviceImpl) verifyMember(
	ctx context.Context,
	username string,
	password string,
) (uint, string, error) {

	// Find the Member Service address through Consul.
	services, err := s.discovery.Discover("member-service")
	if err != nil {
		return 0, "", fmt.Errorf("could not discover Member Service: %w", err)
	}

	if len(services) == 0 {
		return 0, "", errors.New("Member Service is unavailable")
	}

	memberService := services[0]

	// Prepare the credential verification request.
	requestBody := memberCredentialsRequest{
		Username: username,
		Password: password,
	}

	body, err := json.Marshal(requestBody)
	if err != nil {
		return 0, "", fmt.Errorf("could not prepare Member request: %w", err)
	}

	// Build the Member Service URL using its Consul registration.
	url := fmt.Sprintf(
		"http://%s:%d/api/members/verify-credentials",
		memberService.Address,
		memberService.Port,
	)

	// Call Member Service using the shared HTTP client.
	response, err := s.httpClient.Do(
		ctx,
		http.MethodPost,
		url,
		body,
		map[string]string{
			"Content-Type": "application/json",
		},
	)
	if err != nil {
		return 0, "", fmt.Errorf("Member Service request failed: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := httpclient.ReadResponseBody(response)
	if err != nil {
		return 0, "", fmt.Errorf("could not read Member response: %w", err)
	}

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return 0, "", errors.New("Member credentials could not be verified")
	}

	// Read the safe Member information returned by Member Service.
	var result memberVerificationResponse

	if err := json.Unmarshal(responseBody, &result); err != nil {
		return 0, "", fmt.Errorf("invalid Member Service response: %w", err)
	}

	if !result.Success || result.Data.ID == 0 {
		return 0, "", errors.New("invalid Member credentials")
	}

	return result.Data.ID, result.Data.Username, nil
}

// generateToken creates a signed JWT for the authenticated user.
func (s *serviceImpl) generateToken(
	userID uint,
	username string,
	role string,
) (*dto.LoginResponse, error) {

	// Validate the JWT configuration before generating a token.
	if s.jwtSecret == "" {
		return nil, errors.New("JWT secret is not configured")
	}

	if s.tokenDuration <= 0 {
		return nil, errors.New("JWT token duration is invalid")
	}

	// Set the token creation and expiration times.
	now := time.Now()
	expiresAt := now.Add(s.tokenDuration)

	// Prepare the JWT claims.
	claims := tokenClaims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	// Create and sign the JWT using the configured secret.
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, fmt.Errorf("could not generate JWT: %w", err)
	}

	// Return the token and safe user information.
	return &dto.LoginResponse{
		Success:   true,
		Message:   "Login successful",
		Token:     signedToken,
		TokenType: "Bearer",
		ExpiresIn: int64(s.tokenDuration.Seconds()),
		User: dto.UserResponse{
			ID:       userID,
			Username: username,
			Role:     role,
		},
	}, nil
}

// Ensure the bytes package remains available for future request handling.
var _ = bytes.NewBuffer
