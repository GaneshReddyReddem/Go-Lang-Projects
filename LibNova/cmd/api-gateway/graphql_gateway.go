package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// graphQLRequest contains the GraphQL request received by the Gateway.
type graphQLRequest struct {
	Query         string                 `json:"query"`
	OperationName string                 `json:"operationName,omitempty"`
	Variables     map[string]interface{} `json:"variables,omitempty"`
}

// graphQLResult contains the service selected for a GraphQL operation.
type graphQLResult struct {
	ServiceName string
	RootFields  []string
}

// newGraphQLGatewayHandler creates one GraphQL endpoint for all three services.
func newGraphQLGatewayHandler(
	bookProxy gin.HandlerFunc,
	memberProxy gin.HandlerFunc,
	borrowingProxy gin.HandlerFunc,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		// The Gateway supports GraphQL requests through POST only.
		if c.Request.Method != http.MethodPost {
			c.JSON(http.StatusMethodNotAllowed, gin.H{
				"error": "only POST method is supported for GraphQL",
			})
			return
		}

		// Read the GraphQL request.
		request, err := readGraphQLRequest(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		// Identify the service using the root fields in the query.
		result, err := identifyGraphQLService(request.Query)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		// Authentication is required for every GraphQL operation.
		role := c.GetString("role")
		if role != "admin" && role != "member" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authentication is required",
			})
			return
		}

		// Apply Admin and Member permissions.
		if err := authorizeGraphQLOperation(role, result); err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
			})
			return
		}

		// Members must not be able to supply another Member's ID.
		if role == "member" {
			userID, exists := c.Get("user_id")
			if !exists {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error": "member ID is missing from JWT",
				})
				return
			}

			// Add the authenticated Member ID to the GraphQL variables.
			applyMemberIDToVariables(request.Variables, userID)

			// Restore the modified GraphQL request body.
			updatedBody, err := json.Marshal(request)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "unable to prepare GraphQL request",
				})
				return
			}

			c.Request.Body = io.NopCloser(bytes.NewReader(updatedBody))
			c.Request.ContentLength = int64(len(updatedBody))
		}

		// Forward the request to the selected existing service.
		switch result.ServiceName {
		case "book":
			bookProxy(c)

		case "member":
			memberProxy(c)

		case "borrowing":
			borrowingProxy(c)

		default:
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "unsupported GraphQL service",
			})
		}
	}
}

// readGraphQLRequest reads and validates the incoming JSON request.
func readGraphQLRequest(c *gin.Context) (graphQLRequest, error) {
	var request graphQLRequest

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return request, fmt.Errorf("unable to read GraphQL request body")
	}

	if err := json.Unmarshal(body, &request); err != nil {
		return request, fmt.Errorf("request body must contain valid JSON")
	}

	request.Query = strings.TrimSpace(request.Query)
	if request.Query == "" {
		return request, fmt.Errorf("GraphQL query is required")
	}

	// Restore the original body for later processing.
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	c.Request.ContentLength = int64(len(body))

	return request, nil
}

// identifyGraphQLService identifies the service from the GraphQL root fields.
func identifyGraphQLService(query string) (graphQLResult, error) {
	result := graphQLResult{
		RootFields: extractGraphQLRootFields(query),
	}

	if len(result.RootFields) == 0 {
		return result, fmt.Errorf("no GraphQL root fields were found")
	}

	bookFields := map[string]bool{
		"book":       true,
		"books":      true,
		"createBook": true,
		"updateBook": true,
		"deleteBook": true,
	}

	memberFields := map[string]bool{
		"member":       true,
		"members":      true,
		"createMember": true,
		"updateMember": true,
		"deleteMember": true,
	}

	borrowingFields := map[string]bool{
		"borrowing":      true,
		"borrowings":     true,
		"borrowBook":     true,
		"returnBook":     true,
		"deleteBorrowing": true,
	}

	bookFound := false
	memberFound := false
	borrowingFound := false

	for _, field := range result.RootFields {
		if bookFields[field] {
			bookFound = true
		}

		if memberFields[field] {
			memberFound = true
		}

		if borrowingFields[field] {
			borrowingFound = true
		}
	}

	// A single GraphQL request must target only one service.
	serviceCount := 0

	if bookFound {
		serviceCount++
	}
	if memberFound {
		serviceCount++
	}
	if borrowingFound {
		serviceCount++
	}

	if serviceCount == 0 {
		return result, fmt.Errorf(
			"unsupported GraphQL operation; use Book, Member, or Borrowing fields",
		)
	}

	if serviceCount > 1 {
		return result, fmt.Errorf(
			"one GraphQL request cannot mix Book, Member, and Borrowing operations",
		)
	}

	switch {
	case bookFound:
		result.ServiceName = "book"

	case memberFound:
		result.ServiceName = "member"

	case borrowingFound:
		result.ServiceName = "borrowing"
	}

	return result, nil
}

// extractGraphQLRootFields extracts fields directly inside the root selection.
func extractGraphQLRootFields(query string) []string {
	tokens := graphQLTokens(query)

	fields := make([]string, 0)
	braceDepth := 0
	parenthesisDepth := 0
	foundRoot := false

	for i := 0; i < len(tokens); i++ {
		token := tokens[i]

		switch token {
		case "{":
			braceDepth++
			if !foundRoot {
				foundRoot = true
			}
			continue

		case "}":
			braceDepth--
			if braceDepth <= 0 && foundRoot {
				return fields
			}
			continue

		case "(":
			parenthesisDepth++
			continue

		case ")":
			parenthesisDepth--
			continue
		}

		// Only names directly inside the root selection are root fields.
		if !foundRoot || braceDepth != 1 || parenthesisDepth != 0 {
			continue
		}

		// Ignore GraphQL directives.
		if token == "@" {
			i++
			continue
		}

		// Ignore alias names. For example: result: books.
		if i+1 < len(tokens) && tokens[i+1] == ":" {
			i++
			continue
		}

		// Ignore fragment keywords.
		if token == "fragment" || token == "on" {
			continue
		}

		if isGraphQLName(token) {
			fields = append(fields, token)
		}
	}

	return fields
}

// graphQLTokens separates GraphQL names and punctuation.
//
// Comments and quoted strings are ignored so that words inside them
// cannot be mistaken for GraphQL root fields.
func graphQLTokens(query string) []string {
	tokens := make([]string, 0)

	for i := 0; i < len(query); {
		current := query[i]

		// Ignore whitespace and commas.
		if isGraphQLWhitespace(current) || current == ',' {
			i++
			continue
		}

		// Ignore comments.
		if current == '#' {
			for i < len(query) && query[i] != '\n' {
				i++
			}
			continue
		}

		// Ignore GraphQL block strings.
		if i+2 < len(query) && query[i:i+3] == `"""` {
			i += 3

			for i+2 < len(query) && query[i:i+3] != `"""` {
				i++
			}

			if i+2 < len(query) {
				i += 3
			}

			continue
		}

		// Ignore normal strings and escaped characters.
		if current == '"' {
			i++

			for i < len(query) {
				if query[i] == '\\' {
					i += 2
					continue
				}

				if query[i] == '"' {
					i++
					break
				}

				i++
			}

			continue
		}

		// Extract GraphQL names.
		if isGraphQLNameStart(current) {
			start := i
			i++

			for i < len(query) && isGraphQLNameCharacter(query[i]) {
				i++
			}

			tokens = append(tokens, query[start:i])
			continue
		}

		// Keep punctuation for identifying selection sets and arguments.
		tokens = append(tokens, string(current))
		i++
	}

	return tokens
}

// authorizeGraphQLOperation checks the permissions for the authenticated role.
func authorizeGraphQLOperation(
	role string,
	result graphQLResult,
) error {
	// Admin can execute all supported GraphQL operations.
	if role == "admin" {
		return nil
	}

	// Members have restricted permissions.
	switch result.ServiceName {
	case "book":
		for _, field := range result.RootFields {
			switch field {
			case "book", "books":
				// Members can read books.
			default:
				return fmt.Errorf(
					"members can only read Book records",
				)
			}
		}

	case "member":
		for _, field := range result.RootFields {
			if field != "member" {
				return fmt.Errorf(
					"members can only access their own Member details",
				)
			}
		}

	case "borrowing":
		for _, field := range result.RootFields {
			switch field {
			case "borrowings", "borrowBook", "returnBook":
				// Members can view their history, borrow, and return books.
			default:
				return fmt.Errorf(
					"members cannot perform this Borrowing operation",
				)
			}
		}

	default:
		return fmt.Errorf("unsupported GraphQL service")
	}

	return nil
}

// applyMemberIDToVariables adds the authenticated Member ID to GraphQL variables.
func applyMemberIDToVariables(
	variables map[string]interface{},
	userID interface{},
) {
	if variables == nil {
		return
	}

	// Add the Member ID at the top level.
	variables["memberID"] = userID
	variables["member_id"] = userID

	// Update nested input and filter objects.
	for key, value := range variables {
		variables[key] = applyMemberIDToNestedValue(value, userID)
	}
}

// applyMemberIDToNestedValue updates Member IDs inside nested variables.
func applyMemberIDToNestedValue(
	value interface{},
	userID interface{},
) interface{} {
	switch data := value.(type) {
	case map[string]interface{}:
		for key, item := range data {
			normalizedKey := strings.ToLower(
				strings.ReplaceAll(key, "_", ""),
			)

			if normalizedKey == "memberid" {
				data[key] = userID
				continue
			}

			data[key] = applyMemberIDToNestedValue(item, userID)
		}

		// Add both common Member ID field names to input/filter objects.
		data["memberID"] = userID
		data["member_id"] = userID

		return data

	case []interface{}:
		for i, item := range data {
			data[i] = applyMemberIDToNestedValue(item, userID)
		}

		return data

	default:
		return value
	}
}

// isGraphQLWhitespace checks whether a character is GraphQL whitespace.
func isGraphQLWhitespace(value byte) bool {
	return value == ' ' ||
		value == '\t' ||
		value == '\n' ||
		value == '\r'
}

// isGraphQLName checks whether a string is a valid GraphQL name.
func isGraphQLName(value string) bool {
	if value == "" || !isGraphQLNameStart(value[0]) {
		return false
	}

	for i := 1; i < len(value); i++ {
		if !isGraphQLNameCharacter(value[i]) {
			return false
		}
	}

	return true
}

// isGraphQLNameStart checks the first character of a GraphQL name.
func isGraphQLNameStart(value byte) bool {
	return value == '_' ||
		(value >= 'a' && value <= 'z') ||
		(value >= 'A' && value <= 'Z')
}

// isGraphQLNameCharacter checks the remaining characters of a GraphQL name.
func isGraphQLNameCharacter(value byte) bool {
	return isGraphQLNameStart(value) ||
		(value >= '0' && value <= '9')
}