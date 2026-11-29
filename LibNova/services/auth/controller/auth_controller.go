package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lms/services/auth/dto"
	"lms/services/auth/service"
)

// AuthController handles authentication requests.
type AuthController struct {
	authService service.Service
}

// NewAuthController creates a new Auth Controller.
func NewAuthController(authService service.Service) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

// Login authenticates an Admin or Member and returns a JWT.
func (c *AuthController) Login(ctx *gin.Context) {
	var request dto.LoginRequest

	// Read the login details from the request body.
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Username and password are required",
		})
		return
	}

	// Verify credentials and generate a JWT.
	response, err := c.authService.Login(ctx.Request.Context(), request)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Success: false,
			Message: "Invalid username or password",
		})
		return
	}

	// Return the generated JWT and user information.
	ctx.JSON(http.StatusOK, response)
}
