package main

import (
	"strings"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// registerGatewaySwagger registers the Swagger UI and OpenAPI JSON document.
func registerGatewaySwagger(router *gin.Engine) {
	router.GET("/openapi.json", func(c *gin.Context) {
		c.JSON(200, gatewaySwaggerSpec())
	})

	router.GET(
		"/swagger/*any",
		ginSwagger.WrapHandler(
			swaggerFiles.Handler,
			ginSwagger.URL("/openapi.json"),
		),
	)
}

// gatewaySwaggerSpec creates the complete Swagger 2.0 document.
func gatewaySwaggerSpec() gin.H {
	return gin.H{
		"swagger": "2.0",
		"info": gin.H{
			"title":       "Library Management System API Gateway",
			"version":     "1.0.0",
			"description": "Central API Gateway for Authentication, Book, Member, and Borrowing services. Admin has administrative access. Members have restricted read, borrow, and return permissions.",
		},
		"host":     "localhost:8080",
		"basePath": "/",
		"schemes":  []string{"http"},
		"consumes": []string{"application/json"},
		"produces": []string{"application/json"},

		"securityDefinitions": gin.H{
			"BearerAuth": gin.H{
				"type":        "apiKey",
				"name":        "Authorization",
				"in":          "header",
				"description": "Enter Bearer followed by the JWT token returned by POST /api/auth/login.",
			},
		},

		"paths":       gatewaySwaggerPaths(),
		"definitions": gatewaySwaggerDefinitions(),
	}
}

// gatewaySwaggerPaths documents all public Gateway endpoints.
func gatewaySwaggerPaths() gin.H {
	return gin.H{
		"/health": gin.H{
			"get": operation(
				"Gateway health check",
				"Checks whether the API Gateway is running. Authentication is not required.",
				"Health",
				nil,
				nil,
				map[string]string{
					"200": "Gateway is healthy.",
				},
				false,
			),
		},

		"/api/auth/login": gin.H{
			"post": operation(
				"Login",
				"Authenticates an Admin or Member and returns a JWT. This endpoint is public. Use the returned token in Swagger Authorize to access protected endpoints.",
				"Authentication",
				nil,
				bodyParameter("LoginRequest", "Username and password."),
				map[string]string{
					"200": "Login successful. Returns the JWT and authenticated user details.",
					"400": "Invalid request body.",
					"401": "Invalid username or password.",
					"500": "Authentication or token generation failed.",
					"502": "Unable to contact Auth Service.",
				},
				false,
			),
		},

		// Book endpoints.
		"/api/books": gin.H{
			"get": operation(
				"Get books",
				"Returns a filtered, sorted, and paginated list of books. Admin and Member can access this endpoint.",
				"Books",
				bookQueryParameters(),
				nil,
				map[string]string{
					"200": "Returns the matching books and pagination details.",
					"400": "Invalid query parameters.",
					"502": "Unable to contact Book Service.",
					"503": "Book Service is unavailable.",
				},
				true,
			),

			"post": operation(
				"Create book",
				"Creates a new book. Admin role is required.",
				"Books",
				nil,
				bodyParameter("CreateBookRequest", "Book information."),
				map[string]string{
					"201": "Book created successfully.",
					"400": "Invalid book data or ISBN already exists.",
					"403": "Only Admin can create books.",
					"502": "Unable to contact Book Service.",
				},
				true,
			),
		},

		"/api/books/{id}": gin.H{
			"get": operation(
				"Get book by ID",
				"Returns one book using its numeric ID. Admin and Member can access this endpoint.",
				"Books",
				[]interface{}{
					pathParameter("id", "Book ID.", "integer"),
				},
				nil,
				map[string]string{
					"200": "Returns the requested book.",
					"400": "Invalid book ID.",
					"404": "Book not found.",
					"502": "Unable to contact Book Service.",
				},
				true,
			),

			"put": operation(
				"Update book",
				"Updates an existing book. Admin role is required.",
				"Books",
				[]interface{}{
					pathParameter("id", "Book ID.", "integer"),
				},
				bodyParameter("UpdateBookRequest", "Updated book information."),
				map[string]string{
					"200": "Book updated successfully.",
					"400": "Invalid book ID or request body.",
					"403": "Only Admin can update books.",
					"404": "Book not found.",
					"502": "Unable to contact Book Service.",
				},
				true,
			),

			"delete": operation(
				"Delete book",
				"Deletes an existing book. Admin role is required.",
				"Books",
				[]interface{}{
					pathParameter("id", "Book ID.", "integer"),
				},
				nil,
				map[string]string{
					"200": "Book deleted successfully.",
					"400": "Invalid book ID.",
					"403": "Only Admin can delete books.",
					"404": "Book not found.",
					"502": "Unable to contact Book Service.",
				},
				true,
			),
		},

		// Member endpoints.
		"/api/members": gin.H{
			"get": operation(
				"Get members",
				"Returns a filtered, sorted, and paginated list of members. Admin role is required. Members cannot list other member accounts.",
				"Members",
				memberQueryParameters(),
				nil,
				map[string]string{
					"200": "Returns the matching members and pagination details.",
					"400": "Invalid query parameters.",
					"403": "Only Admin can list all members.",
					"502": "Unable to contact Member Service.",
				},
				true,
			),

			"post": operation(
				"Create member",
				"Creates a Member account. Admin role is required. The Member username and password are supplied by Admin.",
				"Members",
				nil,
				bodyParameter("CreateMemberRequest", "New member information."),
				map[string]string{
					"201": "Member created successfully.",
					"400": "Invalid member information or duplicate username/email.",
					"403": "Only Admin can create members.",
					"502": "Unable to contact Member Service.",
				},
				true,
			),
		},

		"/api/members/{id}": gin.H{
			"get": operation(
				"Get member by ID",
				"Admin can retrieve any member. A Member can retrieve only their own details. Member ID must match the authenticated JWT.",
				"Members",
				[]interface{}{
					pathParameter("id", "Member ID.", "integer"),
				},
				nil,
				map[string]string{
					"200": "Returns the member details without the password.",
					"400": "Invalid member ID.",
					"403": "Member cannot access another member's details.",
					"404": "Member not found.",
					"502": "Unable to contact Member Service.",
				},
				true,
			),

			"put": operation(
				"Update member",
				"Updates an existing member. Admin role is required.",
				"Members",
				[]interface{}{
					pathParameter("id", "Member ID.", "integer"),
				},
				bodyParameter("UpdateMemberRequest", "Updated member information."),
				map[string]string{
					"200": "Member updated successfully.",
					"400": "Invalid member ID or request body.",
					"403": "Only Admin can update members.",
					"404": "Member not found.",
					"502": "Unable to contact Member Service.",
				},
				true,
			),

			"delete": operation(
				"Delete member",
				"Deletes an existing member. Admin role is required.",
				"Members",
				[]interface{}{
					pathParameter("id", "Member ID.", "integer"),
				},
				nil,
				map[string]string{
					"200": "Member deleted successfully.",
					"400": "Invalid member ID.",
					"403": "Only Admin can delete members.",
					"404": "Member not found.",
					"502": "Unable to contact Member Service.",
				},
				true,
			),
		},

		// Borrowing endpoints.
		"/api/borrowings": gin.H{
			"get": operation(
				"Get borrowings",
				"Returns borrowing records. Admin can view all borrowing records and apply filters. Members can view only their own borrowing history; the Gateway obtains their Member ID from the JWT.",
				"Borrowings",
				borrowingQueryParameters(),
				nil,
				map[string]string{
					"200": "Returns the matching borrowing records and pagination details.",
					"400": "Invalid query parameters.",
					"403": "Access to another member's borrowing history is forbidden.",
					"502": "Unable to contact Borrowing Service.",
				},
				true,
			),

			"post": operation(
				"Borrow book",
				"Creates a borrowing record. Admin can borrow for a selected Member. For Members, the Gateway replaces the supplied Member ID with the authenticated Member ID from the JWT.",
				"Borrowings",
				nil,
				bodyParameter("CreateBorrowingRequest", "Book ID, Member ID where applicable, and due date."),
				map[string]string{
					"201": "Book borrowed successfully.",
					"400": "Invalid borrowing request, unavailable book, or borrowing limit reached.",
					"403": "Borrowing operation is not permitted.",
					"404": "Book or Member not found.",
					"502": "Unable to contact Borrowing Service or a dependent service.",
				},
				true,
			),
		},

		"/api/borrowings/{id}": gin.H{
			"get": operation(
				"Get borrowing by ID",
				"Admin can retrieve any borrowing record. Members can retrieve only their own borrowing records.",
				"Borrowings",
				[]interface{}{
					pathParameter("id", "Borrowing ID.", "integer"),
				},
				nil,
				map[string]string{
					"200": "Returns the borrowing record.",
					"400": "Invalid borrowing ID.",
					"403": "Member cannot access another member's borrowing record.",
					"404": "Borrowing record not found.",
					"502": "Unable to contact Borrowing Service.",
				},
				true,
			),

			"delete": operation(
				"Delete borrowing",
				"Deletes an eligible borrowing record. Admin role is required.",
				"Borrowings",
				[]interface{}{
					pathParameter("id", "Borrowing ID.", "integer"),
				},
				nil,
				map[string]string{
					"200": "Borrowing record deleted successfully.",
					"400": "Invalid borrowing ID or borrowing status.",
					"403": "Only Admin can delete borrowing records.",
					"404": "Borrowing record not found.",
					"502": "Unable to contact Borrowing Service.",
				},
				true,
			),
		},

		"/api/borrowings/{id}/return": gin.H{
			"post": operation(
				"Return book",
				"Returns a borrowed book. Admin can return any borrowing. Members can return only their own borrowing records.",
				"Borrowings",
				[]interface{}{
					pathParameter("id", "Borrowing ID.", "integer"),
				},
				nil,
				map[string]string{
					"200": "Book returned successfully.",
					"400": "Invalid borrowing ID or book is already returned.",
					"403": "Member cannot return another member's book.",
					"404": "Borrowing record not found.",
					"502": "Unable to contact Borrowing Service.",
				},
				true,
			),
		},

		// One common GraphQL endpoint.
		"/graphql": gin.H{
			"post": operation(
				"Execute GraphQL operation",
				"One common GraphQL endpoint for Book, Member, and Borrowing services. Book root fields: book, books, createBook, updateBook, deleteBook. Member root fields: member, members, createMember, updateMember, deleteMember. Borrowing root fields: borrowing, borrowings, borrowBook, returnBook, deleteBorrowing. A request must target only one service. Admin can execute all supported operations. Members can read books, access their own member details, view their own borrowing history, borrow books, and return their own books.",
				"GraphQL",
				nil,
				bodyParameter("GraphQLRequest", "GraphQL query, optional operationName, and variables."),
				map[string]string{
					"200": "GraphQL response containing data and/or errors.",
					"400": "Invalid GraphQL request or unsupported operation.",
					"401": "Missing, invalid, or expired JWT.",
					"403": "The authenticated role does not have permission.",
					"502": "Downstream service failed.",
					"503": "Downstream service is unavailable.",
				},
				true,
			),
		},
	}
}

// gatewaySwaggerDefinitions contains request and response models.
func gatewaySwaggerDefinitions() gin.H {
	return gin.H{
		"LoginRequest": objectDefinition(
			"Login request",
			[]string{"username", "password"},
			gin.H{
				"username": stringProperty("Admin or Member username."),
				"password": stringProperty("Account password."),
			},
			gin.H{
				"username": "admin",
				"password": "your-admin-password",
			},
		),

		"LoginResponse": objectDefinition(
			"Login response",
			[]string{"token"},
			gin.H{
				"token":      stringProperty("JWT access token."),
				"token_type": stringProperty("Token type. Normally Bearer."),
				"role":       stringProperty("Authenticated role: admin or member."),
				"user_id":    integerProperty("Authenticated user ID. Admin may use zero."),
				"username":   stringProperty("Authenticated username."),
			},
			gin.H{
				"token":      "your-jwt-token",
				"token_type": "Bearer",
				"role":       "admin",
				"user_id":    0,
				"username":   "admin",
			},
		),

		"CreateBookRequest": objectDefinition(
			"Book creation request",
			[]string{
				"title",
				"author",
				"isbn",
				"category",
				"publisher",
				"total_copies",
			},
			bookProperties(),
			gin.H{
				"title":           "The Go Programming Language",
				"author":          "Alan A. A. Donovan",
				"isbn":            "9780134190440",
				"category":        "Programming",
				"publisher":       "Addison-Wesley",
				"total_copies":    5,
				"available_copies": 5,
				"description":     "A book about Go programming.",
			},
		),

		"UpdateBookRequest": objectDefinition(
			"Book update request",
			[]string{
				"title",
				"author",
				"isbn",
				"category",
				"publisher",
				"total_copies",
			},
			bookProperties(),
			gin.H{
				"title":            "Updated Go Programming",
				"author":           "Alan A. A. Donovan",
				"isbn":             "9780134190440",
				"category":         "Programming",
				"publisher":        "Addison-Wesley",
				"total_copies":     8,
				"available_copies": 8,
				"description":      "Updated book description.",
			},
		),

		"BookResponse": objectDefinition(
			"Book response",
			[]string{
				"id",
				"title",
				"author",
				"isbn",
				"category",
				"publisher",
				"total_copies",
				"available_copies",
			},
			gin.H{
				"id":               integerProperty("Book ID."),
				"title":            stringProperty("Book title."),
				"author":           stringProperty("Book author."),
				"isbn":             stringProperty("Unique ISBN."),
				"category":         stringProperty("Book category."),
				"publisher":        stringProperty("Book publisher."),
				"total_copies":     integerProperty("Total number of copies."),
				"available_copies": integerProperty("Number of available copies."),
				"description":      stringProperty("Book description."),
			},
			gin.H{
				"id":               1,
				"title":            "The Go Programming Language",
				"author":           "Alan A. A. Donovan",
				"isbn":             "9780134190440",
				"category":         "Programming",
				"publisher":        "Addison-Wesley",
				"total_copies":     5,
				"available_copies": 5,
				"description":      "A book about Go programming.",
			},
		),

		"CreateMemberRequest": objectDefinition(
			"Member creation request",
			[]string{"name", "age", "email", "phone_number", "password"},
			memberRequestProperties(),
			gin.H{
				"name":         "Ganesh",
				"age":          23,
				"email":        "ganesh@example.com",
				"phone_number": "9876543210",
				"password":     "member-password",
			},
		),

		"UpdateMemberRequest": objectDefinition(
			"Member update request",
			nil,
			memberRequestProperties(),
			gin.H{
				"name":         "Updated Member",
				"age":          24,
				"email":        "updated@example.com",
				"phone_number": "9876543210",
			},
		),

		"MemberResponse": objectDefinition(
			"Member response. Password is never returned.",
			[]string{
				"id",
				"name",
				"username",
				"age",
				"email",
				"phone_number",
			},
			gin.H{
				"id":           integerProperty("Member ID."),
				"name":         stringProperty("Member name."),
				"username":     stringProperty("Member username."),
				"age":          integerProperty("Member age."),
				"email":        stringProperty("Member email address."),
				"phone_number": stringProperty("Member phone number."),
				"created_at":   dateProperty("Member creation timestamp."),
				"updated_at":   dateProperty("Last member update timestamp."),
			},
			gin.H{
				"id":           1,
				"name":         "Ganesh",
				"username":     "Ganesh",
				"age":          23,
				"email":        "ganesh@example.com",
				"phone_number": "9876543210",
				"created_at":   "2026-11-01T10:00:00Z",
				"updated_at":   "2026-11-01T10:00:00Z",
			},
		),

		"CreateBorrowingRequest": objectDefinition(
			"Borrowing creation request",
			[]string{"book_id", "due_date"},
			gin.H{
				"book_id": integerProperty("ID of the book to borrow."),
				"member_id": gin.H{
					"type":        "integer",
					"description": "Member ID. Admin supplies this value. For Members, the Gateway replaces it with the authenticated Member ID from the JWT.",
				},
				"due_date": dateProperty("Due date for returning the book."),
			},
			gin.H{
				"book_id":   1,
				"member_id": 1,
				"due_date":  "2026-12-15T10:00:00Z",
			},
		),

		"BorrowingResponse": objectDefinition(
			"Borrowing response",
			[]string{
				"id",
				"book_id",
				"member_id",
				"borrow_date",
				"due_date",
				"status",
			},
			gin.H{
				"id":          integerProperty("Borrowing record ID."),
				"book_id":     integerProperty("Book ID."),
				"member_id":   integerProperty("Member ID."),
				"borrow_date": dateProperty("Date the book was borrowed."),
				"due_date":    dateProperty("Expected return date."),
				"return_date": dateProperty("Actual return date, if returned."),
				"status":      stringProperty("Borrowing status."),
				"created_at":  dateProperty("Borrowing record creation timestamp."),
				"updated_at":  dateProperty("Last borrowing record update timestamp."),
			},
			gin.H{
				"id":          1,
				"book_id":     1,
				"member_id":   1,
				"borrow_date": "2026-11-29T10:00:00Z",
				"due_date":    "2026-12-15T10:00:00Z",
				"return_date": nil,
				"status":      "borrowed",
				"created_at":  "2026-11-29T10:00:00Z",
				"updated_at":  "2026-11-29T10:00:00Z",
			},
		),

		"GraphQLRequest": objectDefinition(
			"GraphQL HTTP request",
			[]string{"query"},
			gin.H{
				"query": stringProperty("GraphQL query or mutation text."),
				"operationName": stringProperty(
					"Optional operation name.",
				),
				"variables": gin.H{
					"type":                 "object",
					"description":          "Optional GraphQL variables object.",
					"additionalProperties": gin.H{},
				},
			},
			gin.H{
				"query": "query { books { id title author isbn } }",
			},
		),

		"GraphQLResponse": objectDefinition(
			"GraphQL response",
			nil,
			gin.H{
				"data": gin.H{
					"type":                 "object",
					"description":          "GraphQL result data.",
					"additionalProperties": gin.H{},
				},
				"errors": gin.H{
					"type":        "array",
					"description": "GraphQL errors, when present.",
					"items": gin.H{
						"type": "object",
						"properties": gin.H{
							"message": stringProperty("GraphQL error message."),
						},
					},
				},
			},
			gin.H{
				"data": gin.H{
					"books": []interface{}{},
				},
			},
		),

		"ErrorResponse": objectDefinition(
			"Gateway error response",
			[]string{"error"},
			gin.H{
				"error":   stringProperty("Error message."),
				"service": stringProperty("Downstream service name, when applicable."),
			},
			gin.H{
				"error": "invalid or expired token",
			},
		),
	}
}

// bookProperties describes the Book request fields.
func bookProperties() gin.H {
	return gin.H{
		"title":             stringProperty("Book title."),
		"author":            stringProperty("Book author."),
		"isbn":              stringProperty("Unique ISBN."),
		"category":          stringProperty("Book category."),
		"publisher":         stringProperty("Book publisher."),
		"total_copies":      integerProperty("Total number of copies."),
		"available_copies":  integerProperty("Available number of copies."),
		"description":       stringProperty("Book description."),
	}
}

// memberRequestProperties describes the Member request fields.
func memberRequestProperties() gin.H {
	return gin.H{
		"name": stringProperty("Member name and username."),
		"age": gin.H{
			"type":        "integer",
			"format":      "int32",
			"description": "Member age.",
		},
		"email":        stringProperty("Member email address."),
		"phone_number": stringProperty("Member phone number."),
		"password":     stringProperty("Member password. Stored as a bcrypt hash."),
	}
}

// operation creates a Swagger operation with parameters and responses.
func operation(
	summary string,
	description string,
	tag string,
	parameters []interface{},
	body interface{},
	responseDescriptions map[string]string,
	secured bool,
) gin.H {
	params := make([]interface{}, 0)

	if parameters != nil {
		params = append(params, parameters...)
	}

	if body != nil {
		params = append(params, body)
	}

	responses := gin.H{}

	for status, responseDescription := range responseDescriptions {
		response := gin.H{
			"description": responseDescription,
		}

		switch status {
		case "200", "201":
			response["schema"] = responseSchemaForDescription(responseDescription)
		}

		switch status {
		case "400", "401", "403", "404", "500", "502", "503":
			response["schema"] = refSchema("ErrorResponse")
		}

		responses[status] = response
	}

	result := gin.H{
		"tags":        []string{tag},
		"summary":     summary,
		"description": description,
		"parameters":  params,
		"responses":   responses,
	}

	if secured {
		result["security"] = []interface{}{
			gin.H{
				"BearerAuth": []string{},
			},
		}
	}

	return result
}

// responseSchemaForDescription selects a response schema.
func responseSchemaForDescription(description string) gin.H {
	switch {
	case strings.Contains(description, "JWT"):
		return refSchema("LoginResponse")

	case strings.Contains(description, "book"):
		return refSchema("BookResponse")

	case strings.Contains(description, "member"):
		return refSchema("MemberResponse")

	case strings.Contains(description, "borrowing"):
		return refSchema("BorrowingResponse")

	case strings.Contains(description, "GraphQL"):
		return refSchema("GraphQLResponse")

	default:
		return refSchema("ErrorResponse")
	}
}

// bodyParameter creates a Swagger JSON body parameter.
func bodyParameter(definition string, description string) gin.H {
	return gin.H{
		"name":        "body",
		"in":          "body",
		"required":    true,
		"description": description,
		"schema":      refSchema(definition),
	}
}

// pathParameter creates a required URL path parameter.
func pathParameter(
	name string,
	description string,
	dataType string,
) gin.H {
	return gin.H{
		"name":        name,
		"in":          "path",
		"required":    true,
		"type":        dataType,
		"description": description,
	}
}

// queryParameter creates an optional or required URL query parameter.
func queryParameter(
	name string,
	description string,
	dataType string,
	required bool,
) gin.H {
	return gin.H{
		"name":        name,
		"in":          "query",
		"required":    required,
		"type":        dataType,
		"description": description,
	}
}

// objectDefinition creates a Swagger object definition.
func objectDefinition(
	description string,
	required []string,
	properties gin.H,
	example interface{},
) gin.H {
	result := gin.H{
		"type":        "object",
		"description": description,
		"properties":  properties,
		"example":     example,
	}

	if required != nil {
		result["required"] = required
	}

	return result
}

// stringProperty creates a Swagger string property.
func stringProperty(description string) gin.H {
	return gin.H{
		"type":        "string",
		"description": description,
	}
}

// integerProperty creates a Swagger integer property.
func integerProperty(description string) gin.H {
	return gin.H{
		"type":        "integer",
		"format":      "int64",
		"description": description,
	}
}

// dateProperty creates a Swagger date-time property.
func dateProperty(description string) gin.H {
	return gin.H{
		"type":        "string",
		"format":      "date-time",
		"description": description,
	}
}

// refSchema creates a reference to a Swagger definition.
func refSchema(definition string) gin.H {
	return gin.H{
		"$ref": "#/definitions/" + definition,
	}
}

// bookQueryParameters documents Book filtering, sorting, and pagination.
func bookQueryParameters() []interface{} {
	return []interface{}{
		queryParameter("page", "Page number. Defaults to 1.", "integer", false),
		queryParameter("limit", "Records per page. Defaults to 10; maximum 100.", "integer", false),
		queryParameter("title", "Filter by book title.", "string", false),
		queryParameter("author", "Filter by book author.", "string", false),
		queryParameter("isbn", "Filter by ISBN.", "string", false),
		queryParameter("category", "Filter by book category.", "string", false),
		queryParameter("publisher", "Filter by publisher.", "string", false),
		queryParameter("sort_by", "Book field used for sorting.", "string", false),
		queryParameter("sort_order", "Sort order: asc or desc.", "string", false),
	}
}

// memberQueryParameters documents Member filtering, sorting, and pagination.
func memberQueryParameters() []interface{} {
	return []interface{}{
		queryParameter("page", "Page number. Defaults to 1.", "integer", false),
		queryParameter("limit", "Records per page. Defaults to 10; maximum 100.", "integer", false),
		queryParameter("name", "Filter by member name.", "string", false),
		queryParameter("age", "Filter by member age.", "integer", false),
		queryParameter("email", "Filter by email address.", "string", false),
		queryParameter("phone_number", "Filter by phone number.", "string", false),
		queryParameter("sort_by", "Member field used for sorting.", "string", false),
		queryParameter("sort_order", "Sort order: asc or desc.", "string", false),
	}
}

// borrowingQueryParameters documents Borrowing filtering, sorting, and pagination.
func borrowingQueryParameters() []interface{} {
	return []interface{}{
		queryParameter("page", "Page number. Defaults to 1.", "integer", false),
		queryParameter("limit", "Records per page. Defaults to 10; maximum 100.", "integer", false),
		queryParameter("book_id", "Filter by Book ID.", "integer", false),
		queryParameter("member_id", "Filter by Member ID. Member requests are restricted to the authenticated Member ID.", "integer", false),
		queryParameter("status", "Filter by borrowing status.", "string", false),
		queryParameter("sort_by", "Borrowing field used for sorting.", "string", false),
		queryParameter("sort_order", "Sort order: asc or desc.", "string", false),
	}
}