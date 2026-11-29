package controller

import "github.com/gin-gonic/gin"

// Controller defines the HTTP handlers for Book Service.
type Controller interface {
	CreateBook(c *gin.Context)
	GetBook(c *gin.Context)
	UpdateBook(c *gin.Context)
	DeleteBook(c *gin.Context)
	ListBooks(c *gin.Context)
	// BorrowBook decreases the available copies of a book.
	BorrowBook(c *gin.Context)

	// ReturnBook increases the available copies of a book.
	ReturnBook(c *gin.Context)
}
