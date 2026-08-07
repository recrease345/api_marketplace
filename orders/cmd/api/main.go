package main

import (
	"context"
	"encoding/json"
	"log"
	pb "marketplace/proto/catalog"
	"net/http"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "orders"})
	})

	mux.HandleFunc("GET /create-order", func(w http.ResponseWriter, r *http.Request) {
		conn, err := grpc.NewClient(":50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			http.Error(w, "failed to connect to Catalog", http.StatusInternalServerError)
			return
		}

		defer conn.Close()

		client := pb.NewCatalogServiceClient(conn)

		ctx, cancel := context.WithTimeout(r.Context(), time.Second*2)
		defer cancel()

		resp, err := client.GetProductPrice(ctx, &pb.GetProductPriceRequest{ProductId: "b43b7fb4-ef66-44cc-879a-5ad608e51b68"})
		if err != nil {
			http.Error(w, "gRPC call failed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "gRPC call succefuly",
			"exists":  resp.Exists,
			"price":   resp.Price,
		})
	})

	log.Println("orders service is running in 8083 port")
	if err := http.ListenAndServe(":8083", mux); err != nil {
		log.Fatalf("orders service failed: %v", err)
	}
}
