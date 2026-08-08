package domain

import (
	"time"

	"github.com/google/uuid"
)

// БИЗНЕС сущность пользователя
type User struct {
	ID           uuid.UUID
	Username     string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Сессия обновления токена
type RefreshSession struct {
	TokenHash   string    // Хэш рефреш токена
	UserID      uuid.UUID // id владельца
	FamilyID    uuid.UUID // id семьи токенов
	Fingerprint string    // фингерпринт
	ExpiresAt   time.Time // Время истечения токена
	IsRevoked   bool      // отзван ли токен
	CreatedAt   time.Time // Время создания токена
}
