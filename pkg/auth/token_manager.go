package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTmanager struct {
	secret string
}

func NewJWTmanager(secret string) *JWTmanager {
	return &JWTmanager{secret: secret}
}

// Создание нового access token

func (m *JWTmanager) GenerateNewAccessToken(userID uuid.UUID, ttl time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID.String(),            // Владелец токена
		"exp": time.Now().Add(ttl).Unix(), // Время истечения
		"iat": time.Now().Unix(),          // время выпуска
	}

	// Создание токена
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secret))
}

// Проверка access токена для мидлвары
func (m *JWTmanager) VerifyAccessToken(tokenStr string) (uuid.UUID, error) {
	// Парсим токен и передаем функцию для проверки подписи
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		// Проверка алгоритма подписи
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(m.secret), nil
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid token; %w", err)
	}

	// Извлекаем полезную нагрузку
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return uuid.Nil, fmt.Errorf("invalid token claims: %w", err)
	}

	userIDStr, ok := claims["sub"].(string)
	if !ok {
		return uuid.Nil, fmt.Errorf("userid not found in token: %w", err)
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to parse userID: %w", err)
	}

	return userID, nil
}
