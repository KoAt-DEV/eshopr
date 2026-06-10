package userservice

import (
	"context"

	"github.com/KoAt-DEV/eshopr/internal/user/dto"
)

type Service interface {
	Register(ctx context.Context, req dto.RegisterRequest) (*dto.RegisterResponse, error)
	//Login(ctx context.Context, loginreq dto.LoginRequest) (*dto.LoginResponse, error)
}
