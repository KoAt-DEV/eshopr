package utils

import (
	"fmt"
	"time"

	"github.com/KoAt-DEV/eshopr/internal/config"
	"github.com/KoAt-DEV/eshopr/internal/user/domain"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
	jwt.RegisteredClaims
}

func GenerateTokens(user *domain.User, cfg *config.Config) (string, string, error) {
	now := time.Now().UTC()

	accessClaims := &Claims{
		ID:    user.ID.String(),
		Email: user.Email,
		Role:  user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(cfg.JWT.AccessExpire)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	access := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessToken, err := access.SignedString([]byte(cfg.JWT.AccessSecret))
	if err != nil {
		return "", "", fmt.Errorf("GenerateTokens: %w", err)
	}

	refreshClaims := jwt.RegisteredClaims{
		Subject:   user.ID.String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(cfg.JWT.RefreshExpire)),
	}

	refresh := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshToken, err := refresh.SignedString([]byte(cfg.JWT.RefreshSecret))
	if err != nil {
		return "", "", fmt.Errorf("GenerateTokens: %w", err)
	}

	return accessToken, refreshToken, nil
}

func ParseAccessToken(tokenStr string, cfg *config.Config) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("invalid token signng method")
		}
		return []byte(cfg.JWT.AccessSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("ParseAccessToken: %w", err)
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("ParseAccessToken: invalid token: %w", err)
}
