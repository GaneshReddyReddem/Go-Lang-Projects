package model

import "time"

// Borrowing represents a book borrowing transaction.
type Borrowing struct {
	// ID uniquely identifies a borrowing record.
	ID uint `gorm:"primaryKey" json:"id"`

	// BookID references the borrowed book in Book Service.
	BookID uint `gorm:"not null;index" json:"book_id"`

	// MemberID references the member in Member Service.
	MemberID uint `gorm:"not null;index" json:"member_id"`

	// BorrowDate stores when the book was borrowed.
	BorrowDate time.Time `gorm:"not null" json:"borrow_date"`

	// DueDate stores the expected return date.
	DueDate time.Time `gorm:"not null" json:"due_date"`

	// ReturnDate stores the actual return date.
	ReturnDate *time.Time `json:"return_date"`

	// Status stores the current borrowing status.
	Status string `gorm:"size:20;not null;default:borrowed;index" json:"status"`

	// CreatedAt stores when the record was created.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt stores when the record was last updated.
	UpdatedAt time.Time `json:"updated_at"`
}
