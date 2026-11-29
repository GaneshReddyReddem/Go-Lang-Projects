package controller

import "github.com/gin-gonic/gin"

// RegisterRoutes registers all Member Service REST endpoints.
func RegisterRoutes(router *gin.Engine, memberController Controller) {
	// Create a route group for member operations.
	memberRoutes := router.Group("/api/members")
	{
		// Create a new member.
		memberRoutes.POST("", memberController.CreateMember)

		// Retrieve all members with filters, sorting and pagination.
		memberRoutes.GET("", memberController.ListMembers)

		// Retrieve a member using their ID.
		memberRoutes.GET("/:id", memberController.GetMember)

		// Update an existing member.
		memberRoutes.PUT("/:id", memberController.UpdateMember)

		// Delete a member using their ID.
		memberRoutes.DELETE("/:id", memberController.DeleteMember)
	}
}
