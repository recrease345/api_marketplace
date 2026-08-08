package transport

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type AuthUseCase interface {
	GetRefreshTokenTTL() time.Duration
	Register(ctx context.Context, username, email, password string) (uuid.UUID, error)
	Login(ctx context.Context, email, password, fingerprint string) (string, string, error)
	RefreshTokens(ctx context.Context, refreshToken, fingerprint string) (string, string, error)
	Logout(ctx context.Context, refreshToken string) error
	LogoutAll(ctx context.Context, userID uuid.UUID) error
}
