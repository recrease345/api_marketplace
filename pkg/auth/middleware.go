package auth

import (
	"context"
	"marketplace/pkg/response"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// интерфейс tokenmanager
type TokenVerifier interface {
	VerifyAccessToken(tokenString string) (uuid.UUID, error)
}

type AuthMiddleware struct {
	verifier TokenVerifier
}

func NewAuthMiddleware(veriefer TokenVerifier) *AuthMiddleware {
	return &AuthMiddleware{verifier: veriefer}
}

func (m *AuthMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")

		if tokenString == "" {
			tokenString = r.URL.Query().Get("token")
		} else {

			parts := strings.Split(tokenString, " ")
			if len(parts) == 2 && parts[0] == "Bearer" {
				tokenString = parts[1]
			}
		}

		if tokenString == "" {
			response.Error(w, http.StatusUnauthorized, "authorization token is missing")
			return
		}

		userID, err := m.verifier.VerifyAccessToken(tokenString)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, "invalid or expired access token")
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
