package validation

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
)

// ValidateRequired checks whether a string contains a value.
func ValidateRequired(fieldName string, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", fieldName)
	}

	return nil
}

// ValidateEmail checks whether an email address has a valid format.
func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)

	if email == "" {
		return fmt.Errorf("email is required")
	}

	_, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf("invalid email address")
	}

	return nil
}

// ValidatePhone checks whether a phone number contains 10 to 15 digits.
func ValidatePhone(phone string) error {
	phone = strings.TrimSpace(phone)

	pattern := regexp.MustCompile(`^\+?[0-9]{10,15}$`)
	if !pattern.MatchString(phone) {
		return fmt.Errorf("phone number must contain 10 to 15 digits")
	}

	return nil
}

// ValidatePositiveInt checks whether an integer is greater than zero.
func ValidatePositiveInt(fieldName string, value int) error {
	if value <= 0 {
		return fmt.Errorf("%s must be greater than zero", fieldName)
	}

	return nil
}

// ValidatePagination validates page and limit and applies default values.
func ValidatePagination(page int, limit int) (int, int, error) {
	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		limit = 10
	}

	if limit > 100 {
		return 0, 0, fmt.Errorf("limit cannot be greater than 100")
	}

	return page, limit, nil
}

// ValidateSortOrder checks whether the sorting order is ASC or DESC.
func ValidateSortOrder(sortOrder string) (string, error) {
	sortOrder = strings.ToUpper(strings.TrimSpace(sortOrder))

	if sortOrder == "" {
		return "ASC", nil
	}

	if sortOrder != "ASC" && sortOrder != "DESC" {
		return "", fmt.Errorf("sort order must be ASC or DESC")
	}

	return sortOrder, nil
}

// ValidateSortField checks whether the requested sorting field is allowed.
func ValidateSortField(sortField string, allowedFields []string) (string, error) {
	sortField = strings.ToLower(strings.TrimSpace(sortField))

	if sortField == "" {
		return "", nil
	}

	for _, field := range allowedFields {
		if sortField == strings.ToLower(field) {
			return sortField, nil
		}
	}

	return "", fmt.Errorf("invalid sorting field: %s", sortField)
}

// ValidateBorrowingStatus checks whether the borrowing status is supported.
func ValidateBorrowingStatus(status string) (string, error) {
	status = strings.ToLower(strings.TrimSpace(status))

	if status != "borrowed" && status != "returned" {
		return "", fmt.Errorf("status must be borrowed or returned")
	}

	return status, nil
}

/*package validation

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
)

// ValidateRequired checks whether a string contains a value.
func ValidateRequired(fieldName string, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", fieldName)
	}

	return nil
}

// ValidateEmail checks whether an email address has a valid format.
func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)

	if email == "" {
		return fmt.Errorf("email is required")
	}

	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email {
		return fmt.Errorf("enter a valid email address")
	}

	return nil
}

// ValidatePhone checks whether a phone number contains 10 to 15 digits.
func ValidatePhone(phone string) error {
	phone = strings.TrimSpace(phone)

	pattern := regexp.MustCompile(`^[0-9]{10,15}$`)

	if !pattern.MatchString(phone) {
		return fmt.Errorf("phone number must contain 10 to 15 digits")
	}

	return nil
}

// ValidatePositiveInt checks whether an integer is greater than zero.
func ValidatePositiveInt(fieldName string, value int) error {
	if value <= 0 {
		return fmt.Errorf("%s must be greater than zero", fieldName)
	}

	return nil
}

// ValidatePagination checks page and limit values.
// It applies page 1 and limit 10 when values are not provided.
func ValidatePagination(page int, limit int) (int, int, error) {
	if page == 0 {
		page = 1
	}

	if limit == 0 {
		limit = 10
	}

	if page < 1 {
		return 0, 0, fmt.Errorf("page must be greater than or equal to 1")
	}

	if limit < 1 || limit > 100 {
		return 0, 0, fmt.Errorf("limit must be between 1 and 100")
	}

	return page, limit, nil
}

// ValidateSortOrder checks whether the sorting order is ASC or DESC.
func ValidateSortOrder(sortOrder string) (string, error) {
	sortOrder = strings.ToUpper(strings.TrimSpace(sortOrder))

	if sortOrder == "" {
		return "ASC", nil
	}

	if sortOrder != "ASC" && sortOrder != "DESC" {
		return "", fmt.Errorf("sort_order must be ASC or DESC")
	}

	return sortOrder, nil
}

// ValidateSortField checks whether the requested sorting field is allowed.
func ValidateSortField(sortField string, allowedFields []string) (string, error) {
	sortField = strings.TrimSpace(sortField)

	if sortField == "" {
		return "", nil
	}

	for _, field := range allowedFields {
		if sortField == field {
			return sortField, nil
		}
	}

	return "", fmt.Errorf("invalid sort field: %s", sortField)
}
// ValidateBorrowingStatus checks whether the borrowing status is supported.
func ValidateBorrowingStatus(status string) (string, error) {
	status = strings.ToLower(strings.TrimSpace(status))

	if status != "borrowed" && status != "returned" {
		return "", fmt.Errorf("status must be borrowed or returned")
	}

	return status, nil
}
*/
