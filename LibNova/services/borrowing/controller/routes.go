package controller

import "github.com/gin-gonic/gin"

// RegisterRoutes registers all borrowing service REST endpoints.
func RegisterRoutes(router *gin.Engine, borrowingController Controller) {
	// Create a route group for borrowing operations.
	borrowingRoutes := router.Group("/api/borrowings")
	{
		// Borrow a book.
		borrowingRoutes.POST("", borrowingController.BorrowBook)

		// Get all borrowing records with filtering and pagination.
		borrowingRoutes.GET("", borrowingController.ListBorrowings)

		// Get one borrowing record.
		borrowingRoutes.GET("/:id", borrowingController.GetBorrowing)

		// Return a borrowed book.
		borrowingRoutes.POST("/:id/return", borrowingController.ReturnBook)

		// Delete a borrowing record.
		borrowingRoutes.DELETE("/:id", borrowingController.DeleteBorrowing)
	}
}
