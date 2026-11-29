package graphqlapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterRoute registers the GraphQL endpoint with the Gin router.
func RegisterRoute(router *gin.Engine, graphqlHandler http.Handler) {
	router.Any("/graphql", gin.WrapH(graphqlHandler))
}
