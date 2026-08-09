package service

import (
	"context"
	"marketplace/auth/internal/domain"
	"time"

	"github.com/google/uuid"
)

// Интерфейс репозитория пользователя
type AuthUserRepo interface {
	CreateUser(ctx context.Context, user domain.User) (uuid.UUID, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	GetUsernamesByIDs(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]string, error)
}

// Интерфейс репозитория refresh токена
type AuthTokenRepo interface {
	CreateRefreshSession(ctx context.Context, session domain.RefreshSession) error
	GetRefreshSession(ctx context.Context, tokenHash string) (domain.RefreshSession, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
	RevokeAllFamilyTokens(ctx context.Context, familyID uuid.UUID) error
	RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error
}

// jwt manager
type TokenManager interface {
	GenerateNewAccessToken(userID uuid.UUID, ttl time.Duration) (string, error)
	VerifyAccessToken(tokenString string) (uuid.UUID, error)
}

// refresh manager
type RefreshManager interface {
	NewRefreshToken() (string, error)
	Hash(token string) string
}
