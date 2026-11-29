package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lms/services/member/dto"
	"lms/services/member/service"
)

// CredentialController handles Member credential verification requests.
type CredentialController struct {
	memberService service.Service
}

// NewCredentialController creates a credential controller.
func NewCredentialController(memberService service.Service) *CredentialController {
	return &CredentialController{
		memberService: memberService,
	}
}

// VerifyCredentials verifies a Member's username and password.
//
// @Summary Verify Member credentials
// @Description Checks a Member's username and password for Auth Service.
// @Tags Member Authentication
// @Accept json
// @Produce json
// @Param request body dto.CredentialVerificationRequest true "Member credentials"
// @Success 200 {object} dto.CredentialVerificationResponse
// @Failure 400 {object} dto.CredentialVerificationResponse
// @Failure 401 {object} dto.CredentialVerificationResponse
// @Router /api/members/verify-credentials [post]
func (c *CredentialController) VerifyCredentials(ctx *gin.Context) {
	var request dto.CredentialVerificationRequest

	// Read and validate the request body.
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.CredentialVerificationResponse{
			Success: false,
			Message: "Invalid credential request",
		})
		return
	}

	// Verify the credentials through Member Service.
	response, err := c.memberService.VerifyCredentials(request)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, dto.CredentialVerificationResponse{
			Success: false,
			Message: "Invalid username or password",
		})
		return
	}

	// Return safe Member information after successful verification.
	ctx.JSON(http.StatusOK, response)
}
