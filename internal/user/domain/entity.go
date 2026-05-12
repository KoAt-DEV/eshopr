package domain

import (
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID
	Email     string
	FirstName string
	LastName  string
	Address   string
	Active    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (u *User) Validate() error {
	if u.Email == "" {
		return ErrEmailRequired
	}

	if _, err := mail.ParseAddress(u.Email); err != nil {
		return ErrInvalidEmailFormat
	}

	firstName := strings.TrimSpace(u.FirstName)
	if firstName == "" || len(firstName) < 2 {
		return ErrFirstNameTooShort
	}

	lastName := strings.TrimSpace(u.LastName)
	if lastName == "" || len(lastName) < 2 {
		return ErrLastNameTooShort
	}

	return nil
}

func (u *User) IsActive() bool {
	return u.Active
}

func (u *User) Activate() {
	u.Active = true
}

func (u *User) Deactivate() {
	u.Active = false
}
