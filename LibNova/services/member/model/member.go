package model

import "time"

// Member represents a library member stored in the member_db database.
type Member struct {
	// ID is the unique database ID of the member.
	ID uint `gorm:"primaryKey" json:"id"`

	// Name stores the member's full name.
	Name string `gorm:"size:150;not null" json:"name"`

	// Username is the member's login username.
	// It will contain the same value as Name.
	Username string `gorm:"size:150;uniqueIndex;not null" json:"username"`

	// Age stores the member's age.
	Age int `gorm:"not null" json:"age"`

	// Email stores the member's unique email address.
	Email string `gorm:"size:150;uniqueIndex;not null" json:"email"`

	// PhoneNumber stores the member's contact number.
	PhoneNumber string `gorm:"size:20;not null" json:"phone_number"`

	// Password stores the bcrypt hash, never the original password.
	// json:"-" prevents the password hash from being exposed through JSON.
	Password string `gorm:"column:password;not null" json:"-"`

	// CreatedAt stores when the member was created.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt stores when the member was last updated.
	UpdatedAt time.Time `json:"updated_at"`
}
