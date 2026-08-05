package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "auth"})
	})

	log.Println("auth service is running in 8081 port")
	if err := http.ListenAndServe(":8081", mux); err != nil {
		log.Fatalf("auth service failed: %v", err)
	}
}
