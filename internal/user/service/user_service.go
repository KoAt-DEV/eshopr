package userservice

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/KoAt-DEV/eshopr/internal/config"
	"github.com/KoAt-DEV/eshopr/internal/user/domain"
	"github.com/KoAt-DEV/eshopr/internal/user/dto"
	"github.com/KoAt-DEV/eshopr/internal/user/repository"
	"github.com/KoAt-DEV/eshopr/internal/utils"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	cfg            *config.Config
	repo           repository.UserRepository
	logger         *slog.Logger
	GenerateTokens func(*domain.User, *config.Config) (string, string, error)
	HashPassword   func([]byte, int) ([]byte, error)
}

func NewUserService(cfg *config.Config, repo repository.UserRepository, logger *slog.Logger) *UserService {
	return &UserService{
		cfg:            cfg,
		repo:           repo,
		logger:         logger,
		GenerateTokens: utils.GenerateTokens,
		HashPassword:   bcrypt.GenerateFromPassword,
	}
}

func (u *UserService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.RegisterResponse, error) {
	newUser := &domain.User{
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	if err := newUser.Validate(); err != nil {
		u.logger.Error("user input validation failed", "error", err)
		return nil, err
	}

	existing, err := u.repo.FindByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		u.logger.Error("database error", "error", err)
		return nil, err
	}

	if existing != nil {
		u.logger.Warn("registration attempt with existing email", "email", req.Email)
		return nil, domain.ErrUserAlreadyExists
	}

	hash, err := u.HashPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		u.logger.Error("password hashing failed", "error", err)
		return nil, domain.ErrPasswordHashFailed
	}
	newUser.PasswordHash = string(hash)

	if err := u.repo.Create(ctx, newUser); err != nil {
		u.logger.Error("user repo creation failed", "error", err)
		return nil, domain.ErrUserRepoCreateFailed
	}

	accessToken, refreshToken, err := u.GenerateTokens(newUser, u.cfg)
	if err != nil {
		u.logger.Error("token generation failed during registration", "error", err)
	}

	response := &dto.RegisterResponse{
		ID:           newUser.ID,
		Email:        newUser.Email,
		FirstName:    newUser.FirstName,
		Role:         newUser.Role,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		CreatedAt:    newUser.CreatedAt,
	}

	u.logger.Info("user created succefully", "user_id", newUser.ID)
	return response, nil

}
