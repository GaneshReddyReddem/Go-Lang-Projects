package dto

// LoginRequest contains the credentials submitted during login.
type LoginRequest struct {
	// Username is the Admin or Member username.
	Username string `json:"username" binding:"required" example:"admin"`

	// Password is the plain-text password supplied for verification.
	Password string `json:"password" binding:"required" example:"admin@123"`
}

// UserResponse contains safe user information returned after login.
type UserResponse struct {
	// ID is the Member ID. It is zero for the predefined Admin.
	ID uint `json:"id" example:"1"`

	// Username is the authenticated user's username.
	Username string `json:"username" example:"admin"`

	// Role identifies the user's access level.
	Role string `json:"role" enums:"admin,member" example:"admin"`
}

// LoginResponse contains the JWT and authenticated user information.
type LoginResponse struct {
	// Success indicates whether login was successful.
	Success bool `json:"success" example:"true"`

	// Message describes the login result.
	Message string `json:"message" example:"Login successful"`

	// Token is the JWT generated after successful authentication.
	Token string `json:"token"`

	// TokenType identifies the authentication scheme.
	TokenType string `json:"token_type" example:"Bearer"`

	// ExpiresIn indicates the token lifetime in seconds.
	ExpiresIn int64 `json:"expires_in" example:"3600"`

	// User contains safe information about the authenticated user.
	User UserResponse `json:"user"`
}

// ErrorResponse contains a standard authentication error.
type ErrorResponse struct {
	// Success indicates whether the operation succeeded.
	Success bool `json:"success" example:"false"`

	// Message explains why the operation failed.
	Message string `json:"message" example:"Invalid username or password"`
}
