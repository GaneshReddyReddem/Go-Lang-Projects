package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"lms/services/borrowing/dto"
	"lms/services/borrowing/model"
	"lms/services/borrowing/repository"
	"lms/shared/discovery"
	"lms/shared/httpclient"
	"lms/shared/validation"
)

// serviceImpl contains the dependencies required for borrowing operations.
type serviceImpl struct {
	repo       repository.Repository
	httpClient httpclient.Client
	discovery  discovery.Client
	logger     *slog.Logger
}

// NewService creates a borrowing service with its required dependencies.
func NewService(
	repo repository.Repository,
	client httpclient.Client,
	discoveryClient discovery.Client,
	logger *slog.Logger,
) Service {
	return &serviceImpl{
		repo:       repo,
		httpClient: client,
		discovery:  discoveryClient,
		logger:     logger,
	}
}

// bookAPIResponse represents the response returned by Book Service.
type bookAPIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		ID              uint `json:"id"`
		AvailableCopies int  `json:"available_copies"`
	} `json:"data"`
}

// memberAPIResponse represents the response returned by Member Service.
type memberAPIResponse struct {
	Message string `json:"message"`
	Data    struct {
		ID uint `json:"id"`
	} `json:"data"`
}

// callService discovers a service and sends an HTTP request to it.
func (s *serviceImpl) callService(
	ctx context.Context,
	serviceName string,
	method string,
	path string,
	body []byte,
) ([]byte, error) {
	// Find the service through Consul.
	services, err := s.discovery.Discover(serviceName)
	if err != nil {
		return nil, fmt.Errorf("failed to discover %s: %w", serviceName, err)
	}

	if len(services) == 0 {
		return nil, fmt.Errorf("%s is not available", serviceName)
	}

	// Build the URL using the address registered in Consul.
	serviceInfo := services[0]
	url := fmt.Sprintf(
		"http://%s:%d%s",
		strings.TrimRight(serviceInfo.Address, "/"),
		serviceInfo.Port,
		path,
	)

	// The shared HTTP client propagates the Correlation ID from the context.
	response, err := s.httpClient.Do(ctx, method, url, body, nil)
	if err != nil {
		return nil, fmt.Errorf("request to %s failed: %w", serviceName, err)
	}
	defer response.Body.Close()

	// Read the response body.
	responseBody, err := httpclient.ReadResponseBody(response)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s response: %w", serviceName, err)
	}

	// Check whether the external service returned a successful status.
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf(
			"%s returned HTTP %d: %s",
			serviceName,
			response.StatusCode,
			string(responseBody),
		)
	}

	return responseBody, nil
}

// verifyMember checks whether the requested member exists.
func (s *serviceImpl) verifyMember(ctx context.Context, memberID uint) error {
	path := fmt.Sprintf("/api/members/%d", memberID)

	body, err := s.callService(
		ctx,
		"member-service",
		http.MethodGet,
		path,
		nil,
	)
	if err != nil {
		return fmt.Errorf("member verification failed: %w", err)
	}

	var response memberAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("invalid Member Service response: %w", err)
	}

	if response.Data.ID == 0 {
		return fmt.Errorf("member with ID %d was not found", memberID)
	}

	return nil
}

// getBook retrieves book details from Book Service.
func (s *serviceImpl) getBook(
	ctx context.Context,
	bookID uint,
) (*bookAPIResponse, error) {
	path := fmt.Sprintf("/api/books/%d", bookID)

	body, err := s.callService(
		ctx,
		"book-service",
		http.MethodGet,
		path,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("book verification failed: %w", err)
	}

	var response bookAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("invalid Book Service response: %w", err)
	}

	if !response.Success || response.Data.ID == 0 {
		return nil, fmt.Errorf("book with ID %d was not found", bookID)
	}

	return &response, nil
}

// changeBookAvailability calls Book Service to borrow or return a book.
func (s *serviceImpl) changeBookAvailability(
	ctx context.Context,
	bookID uint,
	action string,
) error {
	path := fmt.Sprintf("/api/books/%d/%s", bookID, action)

	_, err := s.callService(
		ctx,
		"book-service",
		http.MethodPost,
		path,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to %s book availability: %w", action, err)
	}

	return nil
}

// BorrowBook creates a borrowing record after checking the book and member.
func (s *serviceImpl) BorrowBook(
	ctx context.Context,
	request dto.BorrowRequest,
) (*dto.BorrowingResponse, error) {
	// Validate the book ID.
	if err := validation.ValidatePositiveInt("Book ID", int(request.BookID)); err != nil {
		return nil, err
	}

	// Validate the member ID.
	if err := validation.ValidatePositiveInt("Member ID", int(request.MemberID)); err != nil {
		return nil, err
	}

	// Check whether the member exists.
	if err := s.verifyMember(ctx, request.MemberID); err != nil {
		return nil, err
	}

	// Retrieve the book and check its availability.
	book, err := s.getBook(ctx, request.BookID)
	if err != nil {
		return nil, err
	}

	if book.Data.AvailableCopies <= 0 {
		return nil, fmt.Errorf(
			"no copies are currently available for book ID %d",
			request.BookID,
		)
	}

	// A member can have a maximum of five active borrowings.
	activeCount, err := s.repo.CountActiveByMember(request.MemberID)
	if err != nil {
		return nil, fmt.Errorf("failed to check member borrowing count: %w", err)
	}

	if activeCount >= 5 {
		return nil, fmt.Errorf("member has reached the maximum limit of 5 active borrowings")
	}

	// Prevent the same member from borrowing the same book twice at once.
	_, count, err := s.repo.List(repository.Filter{
		Page:     1,
		Limit:    1,
		BookID:   request.BookID,
		MemberID: request.MemberID,
		Status:   "borrowed",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to check existing borrowing: %w", err)
	}

	if count > 0 {
		return nil, fmt.Errorf("member already has an active borrowing for this book")
	}

	// Decrease available copies in Book Service.
	if err := s.changeBookAvailability(ctx, request.BookID, "borrow"); err != nil {
		return nil, err
	}

	// Create the borrowing record with a 14-day borrowing period.
	now := time.Now()

	borrowing := &model.Borrowing{
		BookID:     request.BookID,
		MemberID:   request.MemberID,
		BorrowDate: now,
		DueDate:    now.AddDate(0, 0, 14),
		Status:     "borrowed",
	}

	// Save the borrowing record.
	if err := s.repo.Create(borrowing); err != nil {
		// Restore book availability if saving the record fails.
		if compensationErr := s.changeBookAvailability(ctx, request.BookID, "return"); compensationErr != nil {
			s.logger.Error(
				"failed to restore book availability after borrowing creation failed",
				"book_id", request.BookID,
				"error", compensationErr,
			)
		}

		return nil, fmt.Errorf("failed to create borrowing record: %w", err)
	}

	s.logger.Info(
		"book borrowed successfully",
		"borrowing_id", borrowing.ID,
		"book_id", borrowing.BookID,
		"member_id", borrowing.MemberID,
	)

	result := dto.ToBorrowingResponse(*borrowing)
	return &result, nil
}

// ReturnBook returns a borrowed book and updates its borrowing record.
func (s *serviceImpl) ReturnBook(
	ctx context.Context,
	id uint,
) (*dto.BorrowingResponse, error) {
	// Validate the borrowing ID.
	if err := validation.ValidatePositiveInt("Borrowing ID", int(id)); err != nil {
		return nil, err
	}

	// Retrieve the borrowing record.
	borrowing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("borrowing record with ID %d was not found", id)
	}

	// Validate the current borrowing status.
	status, err := validation.ValidateBorrowingStatus(borrowing.Status)
	if err != nil {
		return nil, err
	}

	if status != "borrowed" {
		return nil, fmt.Errorf("this borrowing record has already been returned")
	}

	// Increase available copies in Book Service.
	if err := s.changeBookAvailability(ctx, borrowing.BookID, "return"); err != nil {
		return nil, err
	}

	// Update the borrowing record.
	now := time.Now()
	borrowing.ReturnDate = &now
	borrowing.Status = "returned"

	if err := s.repo.Update(borrowing); err != nil {
		// Restore the previous availability if updating the record fails.
		if compensationErr := s.changeBookAvailability(ctx, borrowing.BookID, "borrow"); compensationErr != nil {
			s.logger.Error(
				"failed to restore book availability after return update failed",
				"book_id", borrowing.BookID,
				"borrowing_id", borrowing.ID,
				"error", compensationErr,
			)
		}

		return nil, fmt.Errorf("failed to update borrowing record: %w", err)
	}

	s.logger.Info(
		"book returned successfully",
		"borrowing_id", borrowing.ID,
		"book_id", borrowing.BookID,
		"member_id", borrowing.MemberID,
	)

	result := dto.ToBorrowingResponse(*borrowing)
	return &result, nil
}

// GetBorrowing retrieves one borrowing record by its ID.
func (s *serviceImpl) GetBorrowing(id uint) (*dto.BorrowingResponse, error) {
	// Validate the borrowing ID.
	if err := validation.ValidatePositiveInt("Borrowing ID", int(id)); err != nil {
		return nil, err
	}

	borrowing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("borrowing record with ID %d was not found", id)
	}

	result := dto.ToBorrowingResponse(*borrowing)
	return &result, nil
}

// DeleteBorrowing deletes a borrowing record by its ID.
func (s *serviceImpl) DeleteBorrowing(id uint) error {
	// Validate the borrowing ID.
	if err := validation.ValidatePositiveInt("Borrowing ID", int(id)); err != nil {
		return err
	}

	// Check that the borrowing record exists before deleting it.
	borrowing, err := s.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("borrowing record with ID %d was not found", id)
	}

	// Do not delete a record while its book is still borrowed.
	status, err := validation.ValidateBorrowingStatus(borrowing.Status)
	if err != nil {
		return err
	}

	if status == "borrowed" {
		return fmt.Errorf("an active borrowing record cannot be deleted")
	}

	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete borrowing record: %w", err)
	}

	return nil
}

// ListBorrowings retrieves borrowing records with filtering and pagination.
func (s *serviceImpl) ListBorrowings(
	filter repository.Filter,
) ([]dto.BorrowingResponse, int64, int, int, error) {
	// Validate the book ID filter when supplied.
	if filter.BookID > 0 {
		if err := validation.ValidatePositiveInt("Book ID", int(filter.BookID)); err != nil {
			return nil, 0, 0, 0, err
		}
	}

	// Validate the member ID filter when supplied.
	if filter.MemberID > 0 {
		if err := validation.ValidatePositiveInt("Member ID", int(filter.MemberID)); err != nil {
			return nil, 0, 0, 0, err
		}
	}

	// Validate the status filter when supplied.
	if filter.Status != "" {
		status, err := validation.ValidateBorrowingStatus(filter.Status)
		if err != nil {
			return nil, 0, 0, 0, err
		}

		filter.Status = status
	}

	// Validate pagination and apply default values.
	page, limit, err := validation.ValidatePagination(filter.Page, filter.Limit)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	filter.Page = page
	filter.Limit = limit

	// Allow sorting only by these database fields.
	allowedFields := []string{
		"id",
		"book_id",
		"member_id",
		"borrow_date",
		"due_date",
		"return_date",
		"status",
		"created_at",
		"updated_at",
	}

	if filter.SortBy == "" {
		filter.SortBy = "id"
	}

	filter.SortBy, err = validation.ValidateSortField(filter.SortBy, allowedFields)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	if filter.SortOrder == "" {
		filter.SortOrder = "ASC"
	}

	filter.SortOrder, err = validation.ValidateSortOrder(filter.SortOrder)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	// Retrieve borrowing records from the repository.
	borrowings, total, err := s.repo.List(filter)
	if err != nil {
		return nil, 0, 0, 0, fmt.Errorf("failed to retrieve borrowing records: %w", err)
	}

	// Convert database models into response DTOs.
	responses := make([]dto.BorrowingResponse, 0, len(borrowings))

	for _, borrowing := range borrowings {
		responses = append(responses, dto.ToBorrowingResponse(borrowing))
	}

	// Calculate the total number of pages.
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	return responses, total, page, totalPages, nil
}
