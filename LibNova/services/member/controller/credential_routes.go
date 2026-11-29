package controller

import "github.com/gin-gonic/gin"

// RegisterCredentialRoutes registers Member credential verification routes.
func RegisterCredentialRoutes(
	router *gin.Engine,
	credentialController *CredentialController,
) {
	memberRoutes := router.Group("/api/members")
	{
		memberRoutes.POST(
			"/verify-credentials",
			credentialController.VerifyCredentials,
		)
	}
}
