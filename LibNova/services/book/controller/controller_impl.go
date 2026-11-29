package controller

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"lms/services/book/dto"
	"lms/services/book/repository"
	"lms/services/book/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// bookController handles HTTP requests for books.
type bookController struct {
	service service.Service
}

// NewController creates the Book Controller.
func NewController(bookService service.Service) Controller {
	return &bookController{
		service: bookService,
	}
}

// sendError returns a clear error message to the API caller.
func sendError(c *gin.Context, status int, message string) {
	c.JSON(status, dto.ErrorResponse{
		Success: false,
		Message: message,
	})
}

// parseBookID reads and validates the book ID from the URL.
func parseBookID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		sendError(c, http.StatusBadRequest, "Invalid book ID. Please provide a positive numeric ID.")
		return 0, false
	}

	return uint(id), true
}

// handleServiceError returns an appropriate HTTP status and the original error message.
func handleServiceError(c *gin.Context, err error) {
	message := err.Error()
	lowerMessage := strings.ToLower(message)

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound),
		strings.Contains(lowerMessage, "book not found"):
		sendError(c, http.StatusNotFound, message)

	case strings.Contains(lowerMessage, "already exists"):
		sendError(c, http.StatusConflict, message)

	case strings.Contains(lowerMessage, "failed to"):
		sendError(c, http.StatusInternalServerError, message)

	default:
		sendError(c, http.StatusBadRequest, message)
	}
}

// CreateBook handles requests to create a new book.
//
// @Summary Create a book
// @Description Creates a new book. The available copies are automatically set equal to total copies.
// @Description Required fields: title (string), author (string), isbn (string), category (string), total_copies (integer greater than zero).
// @Description Optional fields: publisher (string), description (string).
// @Description ISBN must be unique. A duplicate ISBN returns HTTP 409.
// @Tags Books
// @Accept json
// @Produce json
// @Param book body dto.CreateBookRequest true "Book details. Required: title, author, isbn, category, total_copies. Optional: publisher, description."
// @Success 201 {object} dto.BookAPIResponse "Book created successfully"
// @Failure 400 {object} dto.ErrorResponse "Required field missing or invalid total copies"
// @Failure 409 {object} dto.ErrorResponse "ISBN already exists"
// @Failure 500 {object} dto.ErrorResponse "Database error"
// @Router /api/books [post]
func (ctl *bookController) CreateBook(c *gin.Context) {
	var request dto.CreateBookRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		sendError(c, http.StatusBadRequest, "Invalid book request: "+err.Error())
		return
	}

	book, err := ctl.service.CreateBook(request)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dto.BookAPIResponse{
		Success: true,
		Message: "Book created successfully",
		Data:    *book,
	})
}

// GetBook handles requests to retrieve a book by ID.
//
// @Summary Get a book
// @Description Retrieves the complete details of one book using its ID.
// @Description Path parameter: id (integer, required, must be greater than zero).
// @Tags Books
// @Produce json
// @Param id path int true "Unique book ID. Required; must be a positive integer." example(1)
// @Success 200 {object} dto.BookAPIResponse "Book retrieved successfully"
// @Failure 400 {object} dto.ErrorResponse "Invalid book ID"
// @Failure 404 {object} dto.ErrorResponse "Book not found"
// @Failure 500 {object} dto.ErrorResponse "Database error"
// @Router /api/books/{id} [get]
func (ctl *bookController) GetBook(c *gin.Context) {
	id, ok := parseBookID(c)
	if !ok {
		return
	}

	book, err := ctl.service.GetBook(id)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.BookAPIResponse{
		Success: true,
		Message: "Book retrieved successfully",
		Data:    *book,
	})
}

// UpdateBook handles requests to update a book.
//
// @Summary Update a book
// @Description Updates an existing book using its ID.
// @Description Required path parameter: id (positive integer).
// @Description Required body fields: title (string), author (string), isbn (string), category (string), total_copies (integer greater than zero).
// @Description Optional body fields: publisher (string), description (string).
// @Description ISBN must be unique. Total copies cannot be less than the number of borrowed copies.
// @Tags Books
// @Accept json
// @Produce json
// @Param id path int true "Unique book ID. Required; must be a positive integer." example(1)
// @Param book body dto.UpdateBookRequest true "Updated book details. Required: title, author, isbn, category, total_copies. Optional: publisher, description."
// @Success 200 {object} dto.BookAPIResponse "Book updated successfully"
// @Failure 400 {object} dto.ErrorResponse "Invalid input or total copies less than borrowed copies"
// @Failure 404 {object} dto.ErrorResponse "Book not found"
// @Failure 409 {object} dto.ErrorResponse "ISBN already exists"
// @Failure 500 {object} dto.ErrorResponse "Database error"
// @Router /api/books/{id} [put]
func (ctl *bookController) UpdateBook(c *gin.Context) {
	id, ok := parseBookID(c)
	if !ok {
		return
	}

	var request dto.UpdateBookRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		sendError(c, http.StatusBadRequest, "Invalid book request: "+err.Error())
		return
	}

	book, err := ctl.service.UpdateBook(id, request)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.BookAPIResponse{
		Success: true,
		Message: "Book updated successfully",
		Data:    *book,
	})
}

// DeleteBook handles requests to delete a book.
//
// @Summary Delete a book
// @Description Deletes an existing book using its ID.
// @Description Required path parameter: id (integer, must be greater than zero).
// @Tags Books
// @Produce json
// @Param id path int true "Unique book ID. Required; must be a positive integer." example(1)
// @Success 200 {object} dto.MessageAPIResponse "Book deleted successfully"
// @Failure 400 {object} dto.ErrorResponse "Invalid book ID"
// @Failure 404 {object} dto.ErrorResponse "Book not found"
// @Failure 500 {object} dto.ErrorResponse "Database error"
// @Router /api/books/{id} [delete]
func (ctl *bookController) DeleteBook(c *gin.Context) {
	id, ok := parseBookID(c)
	if !ok {
		return
	}

	if err := ctl.service.DeleteBook(id); err != nil {
		handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.MessageAPIResponse{
		Success: true,
		Message: "Book deleted successfully",
	})
}

// ListBooks handles requests to list books with filtering and pagination.
//
// @Summary List books
// @Description Retrieves books with optional filtering, sorting, and pagination.
// @Description All query parameters are optional.
// @Description Defaults: page=1, limit=10, sort_by=title, sort_order=asc.
// @Description Filters: title, author, category. When omitted, no filter is applied.
// @Description Allowed sort_by values: title, author, category, created_at.
// @Description Allowed sort_order values: asc, desc.
// @Tags Books
// @Produce json
// @Param page query int false "Page number. Optional; default 1; minimum 1." example(1)
// @Param limit query int false "Records per page. Optional; default 10; range 1 to 100." example(10)
// @Param title query string false "Filter by book title. Optional; partial match." example(Go)
// @Param author query string false "Filter by author name. Optional; partial match." example(John Smith)
// @Param category query string false "Filter by category. Optional; partial match." example(Programming)
// @Param sort_by query string false "Sort field. Optional; default title." Enums(title,author,category,created_at) example(title)
// @Param sort_order query string false "Sort direction. Optional; default asc." Enums(asc,desc) example(asc)
// @Success 200 {object} dto.BookListAPIResponse "Books retrieved successfully"
// @Failure 400 {object} dto.ErrorResponse "Invalid pagination or sorting parameter"
// @Failure 500 {object} dto.ErrorResponse "Database error"
// @Router /api/books [get]
func (ctl *bookController) ListBooks(c *gin.Context) {
	filter := repository.Filter{
		Title:     strings.TrimSpace(c.Query("title")),
		Author:    strings.TrimSpace(c.Query("author")),
		Category:  strings.TrimSpace(c.Query("category")),
		SortBy:    strings.TrimSpace(c.Query("sort_by")),
		SortOrder: strings.TrimSpace(c.Query("sort_order")),
	}

	// Apply default pagination when query parameters are omitted.
	if c.Query("page") == "" {
		filter.Page = 1
	} else {
		page, err := strconv.Atoi(c.Query("page"))
		if err != nil {
			sendError(c, http.StatusBadRequest, "Page must be a valid positive number")
			return
		}
		filter.Page = page
	}

	if c.Query("limit") == "" {
		filter.Limit = 10
	} else {
		limit, err := strconv.Atoi(c.Query("limit"))
		if err != nil {
			sendError(c, http.StatusBadRequest, "Limit must be a valid positive number")
			return
		}
		filter.Limit = limit
	}

	books, total, page, limit, err := ctl.service.ListBooks(filter)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	c.JSON(http.StatusOK, dto.BookListAPIResponse{
		Success: true,
		Message: "Books retrieved successfully",
		Data:    books,
		Pagination: dto.PaginationResponse{
			TotalRecords: total,
			CurrentPage:  page,
			PageSize:     limit,
			TotalPages:   totalPages,
		},
	})
}

// BorrowBook decreases the available copies of a book.
//
// @Summary Borrow a book copy
// @Description Decreases the available copies of the specified book by one.
// @Tags Books
// @Produce json
// @Param id path int true "Book ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/books/{id}/borrow [post]
func (c *bookController) BorrowBook(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid book ID",
		})
		return
	}

	err = c.service.DecreaseAvailableCopies(uint(id))
	if err != nil {
		if err.Error() == "book not found" {
			ctx.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
			return
		}

		if err.Error() == "no available copies for this book" {
			ctx.JSON(http.StatusConflict, gin.H{"success": false, "message": err.Error()})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "failed to borrow book"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "book availability decreased successfully",
	})
}

// ReturnBook increases the available copies of a book.
//
// @Summary Return a book copy
// @Description Increases the available copies of the specified book by one.
// @Tags Books
// @Produce json
// @Param id path int true "Book ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/books/{id}/return [post]
func (c *bookController) ReturnBook(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid book ID",
		})
		return
	}

	err = c.service.IncreaseAvailableCopies(uint(id))
	if err != nil {
		if err.Error() == "book not found" {
			ctx.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
			return
		}

		if err.Error() == "all copies are already available" {
			ctx.JSON(http.StatusConflict, gin.H{"success": false, "message": err.Error()})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "failed to return book"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "book availability increased successfully",
	})
}
