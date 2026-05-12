package repository

import (
	"github.com/KoAt-DEV/eshopr/internal/user/domain"
	"github.com/google/uuid"
)

type UserRepository interface {
	Create(user *domain.User) error
	FindByID(id uuid.UUID) (*domain.User, error)
	FindByEmail(email string) (*domain.User, error)
}
