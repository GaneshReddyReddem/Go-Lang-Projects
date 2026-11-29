package response

import "github.com/gin-gonic/gin"

// Pagination contains metadata for paginated API responses.
type Pagination struct {
	TotalRecords int64 `json:"total_records"`
	CurrentPage  int   `json:"current_page"`
	PageSize     int   `json:"page_size"`
	TotalPages   int   `json:"total_pages"`
}

// APIResponse provides a common structure for all API responses.
type APIResponse struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
	Error      string      `json:"error,omitempty"`
}

// Success sends a successful API response.
func Success(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Paginated sends a successful paginated API response.
func Paginated(
	c *gin.Context,
	statusCode int,
	message string,
	data interface{},
	totalRecords int64,
	currentPage int,
	pageSize int,
) {
	// Calculate the total number of pages.
	totalPages := 0

	if pageSize > 0 {
		totalPages = int((totalRecords + int64(pageSize) - 1) / int64(pageSize))
	}

	// Send the data and pagination information together.
	c.JSON(statusCode, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
		Pagination: &Pagination{
			TotalRecords: totalRecords,
			CurrentPage:  currentPage,
			PageSize:     pageSize,
			TotalPages:   totalPages,
		},
	})
}

// Error sends a common error API response.
func Error(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, APIResponse{
		Success: false,
		Message: message,
		Error:   message,
	})
}
