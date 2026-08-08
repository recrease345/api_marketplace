package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type refreshManager struct{}

func NewRefreshManager() *refreshManager {
	return &refreshManager{}
}

// Создание случайного рефреш токена криптографически
func (m *refreshManager) NewRefreshToken() (string, error) {
	b := make([]byte, 32)

	// Генерация токена
	_, err := rand.Read(b)
	if err != nil {
		return "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return hex.EncodeToString(b), nil
}

// Хэширование токена
func (m *refreshManager) Hash(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
