package domain

import "errors"

var (
	ErrEmailRequired         = errors.New("email is required")
	ErrInvalidEmailFormat    = errors.New("invalid email format")
	ErrUserAlreadyExists     = errors.New("user already exist")
	ErrUserNotFound          = errors.New("user not found")
	ErrFirstNameTooShort     = errors.New("first name must be at least 2 character")
	ErrLastNameTooShort      = errors.New("last name must be at least 2 character")
	ErrPasswordHashFailed    = errors.New("failed to hash password")
	ErrUserRepoCreateFailed  = errors.New("failed to create user repo")
	ErrTokenGenerationFailed = errors.New("failed to generate tokens")
)
