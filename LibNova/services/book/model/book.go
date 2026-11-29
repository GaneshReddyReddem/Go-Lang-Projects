package model

import "time"

// Book represents a book stored in the book database.
type Book struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Title           string    `gorm:"size:200;not null" json:"title"`
	Author          string    `gorm:"size:150;not null" json:"author"`
	ISBN            string    `gorm:"size:20;uniqueIndex;not null" json:"isbn"`
	Category        string    `gorm:"size:100;not null" json:"category"`
	Publisher       string    `gorm:"size:150" json:"publisher"`
	TotalCopies     int       `gorm:"not null" json:"total_copies"`
	AvailableCopies int       `gorm:"not null" json:"available_copies"`
	Description     string    `gorm:"type:text" json:"description"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
