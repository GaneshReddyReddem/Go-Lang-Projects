package routes

import (
	"net/http"

	"lms/services/book/controller"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers all Book REST and GraphQL API routes.
func RegisterRoutes(
	router *gin.Engine,
	bookController controller.Controller,
	graphqlHandler http.Handler,
) {
	// Register Book REST API routes.
	bookRoutes := router.Group("/api/books")
	{
		bookRoutes.POST("", bookController.CreateBook)
		bookRoutes.GET("", bookController.ListBooks)
		bookRoutes.GET("/:id", bookController.GetBook)
		bookRoutes.PUT("/:id", bookController.UpdateBook)
		bookRoutes.DELETE("/:id", bookController.DeleteBook)
		bookRoutes.POST("/:id/borrow", bookController.BorrowBook)
		bookRoutes.POST("/:id/return", bookController.ReturnBook)
	}

	// Register Book GraphQL endpoint and built-in GraphiQL interface.
	router.Any("/graphql", gin.WrapH(graphqlHandler))
}
