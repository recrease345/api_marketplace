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
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "inventory"})
	})

	log.Println("inventrory service is running in 8084 port")
	if err := http.ListenAndServe(":8084", mux); err != nil {
		log.Fatalf("inventory service failed: %v", err)
	}
}
