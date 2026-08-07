package response

import (
	"encoding/json"
	"net/http"
)

// Успешный http ответ с данными
func Success(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if data != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": data,
		})
	}
}

// http ответ с ошибкой
func Error(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": message,
	})
}
