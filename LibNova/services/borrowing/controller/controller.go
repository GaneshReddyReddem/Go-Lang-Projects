package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"lms/services/borrowing/dto"
	"lms/services/borrowing/repository"
	"lms/services/borrowing/service"
)

// Controller defines the HTTP handlers for borrowing operations.
type Controller interface {
	// BorrowBook handles requests to borrow a book.
	BorrowBook(c *gin.Context)

	// ReturnBook handles requests to return a borrowed book.
	ReturnBook(c *gin.Context)

	// GetBorrowing retrieves one borrowing record.
	GetBorrowing(c *gin.Context)

	// DeleteBorrowing deletes a borrowing record.
	DeleteBorrowing(c *gin.Context)

	// ListBorrowings retrieves borrowing records with filters.
	ListBorrowings(c *gin.Context)
}

// controllerImpl connects HTTP requests to the borrowing service.
type controllerImpl struct {
	service service.Service
}

// NewController creates a borrowing controller.
func NewController(borrowingService service.Service) Controller {
	return &controllerImpl{
		service: borrowingService,
	}
}

// BorrowBook handles requests to borrow a book.
//
// @Summary Borrow a book
// @Description Creates a borrowing record after checking the book and member. The borrowing period is 14 days.
// @Tags Borrowings
// @Accept json
// @Produce json
// @Param request body dto.BorrowRequest true "Borrowing request details: book_id and member_id"
// @Success 201 {object} dto.BorrowingAPIResponse "Book borrowed successfully"
// @Failure 400 {object} dto.ErrorResponse "Invalid input, unavailable book, or borrowing limit reached"
// @Failure 500 {object} dto.ErrorResponse "Internal server error"
// @Router /api/borrowings [post]
func (ctrl *controllerImpl) BorrowBook(c *gin.Context) {
	var request dto.BorrowRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid borrowing request: " + err.Error(),
		})
		return
	}

	// Pass the request context to preserve the Correlation ID.
	result, err := ctrl.service.BorrowBook(c.Request.Context(), request)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.BorrowingAPIResponse{
		Success: true,
		Message: "Book borrowed successfully",
		Data:    *result,
	})
}

// ReturnBook handles requests to return a borrowed book.
//
// @Summary Return a borrowed book
// @Description Returns a borrowed book and updates its borrowing record.
// @Tags Borrowings
// @Produce json
// @Param id path int true "Borrowing record ID" example(1)
// @Success 200 {object} dto.BorrowingAPIResponse "Book returned successfully"
// @Failure 400 {object} dto.ErrorResponse "Invalid borrowing ID or record already returned"
// @Failure 404 {object} dto.ErrorResponse "Borrowing record not found"
// @Router /api/borrowings/{id}/return [post]
func (ctrl *controllerImpl) ReturnBook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid borrowing ID",
		})
		return
	}

	result, err := ctrl.service.ReturnBook(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.BorrowingAPIResponse{
		Success: true,
		Message: "Book returned successfully",
		Data:    *result,
	})
}

// GetBorrowing handles requests to retrieve one borrowing record.
//
// @Summary Get a borrowing record
// @Description Retrieves a borrowing record using its ID.
// @Tags Borrowings
// @Produce json
// @Param id path int true "Borrowing record ID" example(1)
// @Success 200 {object} dto.BorrowingAPIResponse "Borrowing record retrieved successfully"
// @Failure 400 {object} dto.ErrorResponse "Invalid borrowing ID"
// @Failure 404 {object} dto.ErrorResponse "Borrowing record not found"
// @Router /api/borrowings/{id} [get]
func (ctrl *controllerImpl) GetBorrowing(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid borrowing ID",
		})
		return
	}

	result, err := ctrl.service.GetBorrowing(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.BorrowingAPIResponse{
		Success: true,
		Message: "Borrowing record retrieved successfully",
		Data:    *result,
	})
}

// DeleteBorrowing handles requests to delete a borrowing record.
//
// @Summary Delete a borrowing record
// @Description Deletes a returned borrowing record. Active borrowing records cannot be deleted.
// @Tags Borrowings
// @Produce json
// @Param id path int true "Borrowing record ID" example(1)
// @Success 200 {object} dto.ErrorResponse "Borrowing record deleted successfully"
// @Failure 400 {object} dto.ErrorResponse "Invalid ID or active borrowing record"
// @Failure 404 {object} dto.ErrorResponse "Borrowing record not found"
// @Router /api/borrowings/{id} [delete]
func (ctrl *controllerImpl) DeleteBorrowing(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "Invalid borrowing ID",
		})
		return
	}

	if err := ctrl.service.DeleteBorrowing(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.ErrorResponse{
		Success: true,
		Message: "Borrowing record deleted successfully",
	})
}

// ListBorrowings handles requests to retrieve borrowing records with filters.
//
// @Summary List borrowing records
// @Description Retrieves borrowing records using filtering, sorting, and pagination.
// @Tags Borrowings
// @Produce json
// @Param page query int false "Page number (default: 1)" minimum(1) example(1)
// @Param limit query int false "Records per page (default: 10, maximum: 100)" minimum(1) maximum(100) example(10)
// @Param book_id query int false "Filter by Book ID" minimum(1) example(1)
// @Param member_id query int false "Filter by Member ID" minimum(1) example(2)
// @Param status query string false "Filter by borrowing status" Enums(borrowed, returned) example(borrowed)
// @Param sort_by query string false "Field used for sorting" Enums(id, book_id, member_id, borrow_date, due_date, return_date, status, created_at, updated_at) example(borrow_date)
// @Param sort_order query string false "Sorting order" Enums(ASC, DESC) example(ASC)
// @Success 200 {object} dto.BorrowingListAPIResponse "Borrowing records retrieved successfully"
// @Failure 400 {object} dto.ErrorResponse "Invalid query parameters"
// @Failure 500 {object} dto.ErrorResponse "Internal server error"
// @Router /api/borrowings [get]
func (ctrl *controllerImpl) ListBorrowings(c *gin.Context) {
	page, err := readQueryInt(c, "page")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	limit, err := readQueryInt(c, "limit")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	bookID, err := readQueryInt(c, "book_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	memberID, err := readQueryInt(c, "member_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	filter := repository.Filter{
		Page:      page,
		Limit:     limit,
		BookID:    uint(bookID),
		MemberID:  uint(memberID),
		Status:    c.Query("status"),
		SortBy:    c.Query("sort_by"),
		SortOrder: c.Query("sort_order"),
	}

	results, total, currentPage, totalPages, err := ctrl.service.ListBorrowings(filter)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.BorrowingListAPIResponse{
		Success:    true,
		Message:    "Borrowing records retrieved successfully",
		Data:       results,
		Total:      total,
		Page:       currentPage,
		TotalPages: totalPages,
		Limit:      filter.Limit,
	})
}

// readQueryInt reads an optional integer query parameter.
func readQueryInt(c *gin.Context, key string) (int, error) {
	value := c.Query(key)
	if value == "" {
		return 0, nil
	}

	result, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid integer", key)
	}

	if result < 0 {
		return 0, fmt.Errorf("%s cannot be negative", key)
	}

	return result, nil
}
