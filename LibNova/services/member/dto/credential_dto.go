package dto

// CredentialVerificationRequest contains the Member login credentials.
type CredentialVerificationRequest struct {
	// Username is the Member's registered username.
	Username string `json:"username" binding:"required" example:"ganesh"`

	// Password is the plain-text password supplied during login.
	Password string `json:"password" binding:"required" example:"Member@123"`
}

// CredentialVerificationResponse contains the verification result.
type CredentialVerificationResponse struct {
	// Success indicates whether the credentials are valid.
	Success bool `json:"success" example:"true"`

	// Message describes the verification result.
	Message string `json:"message" example:"Credentials verified successfully"`

	// Data contains safe Member information after successful verification.
	Data *CredentialMemberResponse `json:"data,omitempty"`
}

// CredentialMemberResponse contains safe Member details.
type CredentialMemberResponse struct {
	// ID is the Member's unique ID.
	ID uint `json:"id" example:"1"`

	// Username is the Member's registered username.
	Username string `json:"username" example:"ganesh"`
}
