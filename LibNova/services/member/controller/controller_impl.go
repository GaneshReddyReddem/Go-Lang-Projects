package controller

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"lms/services/member/dto"
	"lms/services/member/repository"
	"lms/services/member/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// memberController handles HTTP requests for Member Service.
type memberController struct {
	memberService service.Service
}

// NewController creates a new Member Controller.
func NewController(memberService service.Service) Controller {
	return &memberController{
		memberService: memberService,
	}
}

// CreateMember handles creating a new member.
//
// @Summary Create a member
// @Description Creates a member with a username equal to the member name.
// @Tags Members
// @Accept json
// @Produce json
// @Param request body dto.CreateMemberRequest true "Member details"
// @Success 201 {object} dto.MemberResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/members [post]
func (c *memberController) CreateMember(ctx *gin.Context) {
	var request dto.CreateMemberRequest

	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	member, err := c.memberService.CreateMember(request)
	if err != nil {
		handleServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "member created successfully",
		"data":    member,
	})
}

// GetMember handles retrieving a member by ID.
//
// @Summary Get a member by ID
// @Description Retrieves one member using the member ID.
// @Tags Members
// @Produce json
// @Param id path int true "Member ID"
// @Success 200 {object} dto.MemberResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/members/{id} [get]
func (c *memberController) GetMember(ctx *gin.Context) {
	id, err := parseMemberID(ctx)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	member, err := c.memberService.GetMember(id)
	if err != nil {
		handleServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "member retrieved successfully",
		"data":    member,
	})
}

// ListMembers handles retrieving members with filtering, sorting and pagination.
//
// @Summary Get all members
// @Description Retrieves members with optional filtering, sorting and pagination.
// @Tags Members
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Records per page" default(10)
// @Param name query string false "Filter by member name"
// @Param age query int false "Filter by age"
// @Param email query string false "Filter by email"
// @Param phone_number query string false "Filter by phone number"
// @Param sort_by query string false "Sort field: name, age, email, phone_number, created_at, updated_at" default(name)
// @Param sort_order query string false "ASC or DESC" default(ASC)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/members [get]
func (c *memberController) ListMembers(ctx *gin.Context) {
	page, err := parseQueryInt(ctx, "page", 0)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, "page must be a valid integer")
		return
	}

	limit, err := parseQueryInt(ctx, "limit", 0)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, "limit must be a valid integer")
		return
	}

	var age *int
	if ageValue := strings.TrimSpace(ctx.Query("age")); ageValue != "" {
		parsedAge, err := strconv.Atoi(ageValue)
		if err != nil {
			sendError(ctx, http.StatusBadRequest, "age must be a valid integer")
			return
		}
		age = &parsedAge
	}

	filter := repository.Filter{
		Page:        page,
		Limit:       limit,
		Name:        ctx.Query("name"),
		Age:         age,
		Email:       ctx.Query("email"),
		PhoneNumber: ctx.Query("phone_number"),
		SortBy:      ctx.DefaultQuery("sort_by", "name"),
		SortOrder:   ctx.DefaultQuery("sort_order", "ASC"),
	}

	members, total, currentPage, currentLimit, err := c.memberService.ListMembers(filter)
	if err != nil {
		handleServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "members retrieved successfully",
		"data":    members,
		"pagination": gin.H{
			"total_records": total,
			"page":          currentPage,
			"limit":         currentLimit,
			"total_pages":   calculateTotalPages(total, currentLimit),
		},
	})
}

// UpdateMember handles updating an existing member.
//
// @Summary Update a member
// @Description Updates member details. Password is optional and is never returned.
// @Tags Members
// @Accept json
// @Produce json
// @Param id path int true "Member ID"
// @Param request body dto.UpdateMemberRequest true "Updated member details"
// @Success 200 {object} dto.MemberResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/members/{id} [put]
func (c *memberController) UpdateMember(ctx *gin.Context) {
	id, err := parseMemberID(ctx)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	var request dto.UpdateMemberRequest

	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	member, err := c.memberService.UpdateMember(id, request)
	if err != nil {
		handleServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "member updated successfully",
		"data":    member,
	})
}

// DeleteMember handles deleting a member.
//
// @Summary Delete a member
// @Description Deletes a member using the member ID.
// @Tags Members
// @Produce json
// @Param id path int true "Member ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/members/{id} [delete]
func (c *memberController) DeleteMember(ctx *gin.Context) {
	id, err := parseMemberID(ctx)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := c.memberService.DeleteMember(id); err != nil {
		handleServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "member deleted successfully",
	})
}

// parseMemberID reads and validates the member ID from the URL.
func parseMemberID(ctx *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("member ID must be a valid positive integer")
	}

	return uint(id), nil
}

// parseQueryInt reads an optional integer query parameter.
func parseQueryInt(ctx *gin.Context, key string, defaultValue int) (int, error) {
	value := strings.TrimSpace(ctx.Query(key))

	if value == "" {
		return defaultValue, nil
	}

	return strconv.Atoi(value)
}

// calculateTotalPages calculates the total number of pages.
func calculateTotalPages(total int64, limit int) int {
	if limit <= 0 || total == 0 {
		return 0
	}

	return int((total + int64(limit) - 1) / int64(limit))
}

// sendError sends a consistent error response.
func sendError(ctx *gin.Context, status int, message string) {
	ctx.JSON(status, gin.H{
		"message": message,
	})
}

// handleServiceError maps service errors to HTTP status codes.
func handleServiceError(ctx *gin.Context, err error) {
	message := err.Error()
	lowerMessage := strings.ToLower(message)

	switch {
	case strings.Contains(lowerMessage, "not found"):
		sendError(ctx, http.StatusNotFound, message)

	case strings.Contains(lowerMessage, "already exists"),
		strings.Contains(lowerMessage, "duplicate key"):
		sendError(ctx, http.StatusConflict, message)

	case errors.Is(err, gorm.ErrRecordNotFound):
		sendError(ctx, http.StatusNotFound, "member not found")

	case strings.Contains(lowerMessage, "required"),
		strings.Contains(lowerMessage, "valid"),
		strings.Contains(lowerMessage, "must"),
		strings.Contains(lowerMessage, "invalid"),
		strings.Contains(lowerMessage, "email"),
		strings.Contains(lowerMessage, "phone"):
		sendError(ctx, http.StatusBadRequest, message)

	default:
		sendError(ctx, http.StatusInternalServerError, "internal server error")
	}
}
