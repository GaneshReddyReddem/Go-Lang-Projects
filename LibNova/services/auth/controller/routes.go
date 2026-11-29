package controller

import "github.com/gin-gonic/gin"

// RegisterRoutes registers all Auth Service REST endpoints.
func RegisterRoutes(router *gin.Engine, authController *AuthController) {
	// Create the authentication route group.
	authRoutes := router.Group("/api/auth")
	{
		// Authenticate Admin or Member and generate a JWT.
		authRoutes.POST("/login", authController.Login)
	}
}
