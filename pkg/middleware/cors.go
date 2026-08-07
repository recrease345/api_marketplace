package middleware

import "net/http"

type CORSConfig struct {
	AllowedOrigins []string
}

func NewCORS(allowedOrigins []string) *CORSConfig {
	return &CORSConfig{AllowedOrigins: allowedOrigins}
}

// мидлвара проверяет origin и добавляет cors заголовки

func (c *CORSConfig) CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		allowed := false

		for _, o := range c.AllowedOrigins {
			if o == origin || o == "*" {
				allowed = true
				break
			}
		}

		// выставляем хеддеры
		if allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)

			w.Header().Set("Access-Control-Allow-Credentials", "true")

			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")

			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

			// защита от кэширования
			w.Header().Add("Vary", "Origin")
		}

		// preflight запрос на проверку прав

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
