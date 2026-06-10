package userhandler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/KoAt-DEV/eshopr/internal/user/domain"
	"github.com/KoAt-DEV/eshopr/internal/user/dto"
	userservice "github.com/KoAt-DEV/eshopr/internal/user/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	userService userservice.Service
	logger      *slog.Logger
	validate    *validator.Validate
}

func NewUserHandler(userService userservice.Service, logger *slog.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
		validate:    validator.New(),
	}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("invalid request body", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if err := h.validate.Struct(&req); err != nil {
		h.logger.Error("validation failed", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx := c.Request.Context()
	resp, err := h.userService.Register(ctx, req)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserAlreadyExists):
			h.logger.Error("user already exist with this email", "error", err)
			return
		case errors.Is(err, domain.ErrPasswordHashFailed):
			h.logger.Error("password hashing failed", "error", err)
			return
		case errors.Is(err, domain.ErrTokenGenerationFailed):
			h.logger.Error("token generation failed during registration", "error", err)
			return
		case errors.Is(err, domain.ErrUserRepoCreateFailed):
			h.logger.Error("user repo creation failed", "error", err)
			return
		default:
			h.logger.Error("unexpected error during registration", "error", err)
		}
	}

	c.JSON(http.StatusCreated, resp)
}
