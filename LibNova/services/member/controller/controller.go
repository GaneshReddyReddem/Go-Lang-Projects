package controller

import "github.com/gin-gonic/gin"

// Controller defines the HTTP handlers for Member Service.
type Controller interface {
	// CreateMember handles member creation.
	CreateMember(c *gin.Context)

	// GetMember handles retrieving a member by ID.
	GetMember(c *gin.Context)

	// ListMembers handles retrieving all members.
	ListMembers(c *gin.Context)

	// UpdateMember handles updating an existing member.
	UpdateMember(c *gin.Context)

	// DeleteMember handles deleting a member.
	DeleteMember(c *gin.Context)
}
