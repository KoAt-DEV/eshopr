package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/KoAt-DEV/eshopr/internal/database"
	"github.com/KoAt-DEV/eshopr/internal/user/domain"
	"github.com/google/uuid"
)

type UserDBRepo struct {
	db *database.Database
}

func NewUserDBRepo(db *database.Database) *UserDBRepo {
	return &UserDBRepo{db: db}
}

func (u *UserDBRepo) Create(ctx context.Context, user *domain.User) error {
	query := `
	INSERT INTO users(email, first_name, last_name, password_hash)
	VALUES ($1, $2, $3, $4)
	RETURNING id, role, created_at, updated_at
	`

	err := u.db.QueryRowContext(ctx, query,
		user.Email,
		user.FirstName,
		user.LastName,
		user.PasswordHash,
	).Scan(&user.ID, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return fmt.Errorf("UserDBRepo.Create: %w", err)
	}

	return nil

}

func (u *UserDBRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	query := `
	SELECT(id, email, first_name, last_name, active, created_at, updated_at)
	FROM users
	WHERE id = $1
	`
	user := &domain.User{}
	err := u.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.FirstName,
		&user.LastName,
		&user.Active,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("UserDBRepo.FindByID: %w", err)
	}

	return user, nil
}

func (u *UserDBRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
	SELECT(id, email, first_name, last_name, active, created_at, updated_at)
	FROM users
	WHERE email = $1
	`
	user := &domain.User{}
	err := u.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.FirstName,
		&user.LastName,
		&user.Active,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("UserDBRepo.FindByEmail: %w", err)
	}

	return user, nil
}
