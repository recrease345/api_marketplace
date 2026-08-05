package main

import (
	"context"
	"encoding/json"
	"log"
	pb "marketplace/proto/catalog"
	"net"
	"net/http"

	"google.golang.org/grpc"
)

type CatalogService struct {
	pb.UnimplementedCatalogServiceServer
}

func (s *CatalogService) GetProductPrice(ctx context.Context, req *pb.GetProductPriceRequest) (*pb.GetProductPriceResponse, error) {
	log.Printf("received gRPC request for product_id: %s", req.GetProductId())

	if req.GetProductId() == "123" {
		return &pb.GetProductPriceResponse{
			Exists: true,
			Price:  1500,
		}, nil
	}

	return &pb.GetProductPriceResponse{
		Exists: false,
		Price:  0,
	}, nil
}

func StartGRPCServer() {
	lis, err := net.Listen("tcp", ":50051") // слушаем 50051 tcp порт
	if err != nil {
		log.Fatalf("failed to listen on :50051: %v", err)
		return
	}

	grpcServer := grpc.NewServer() // создаем сервер

	pb.RegisterCatalogServiceServer(grpcServer, &CatalogService{}) // регаем  catalog в сервере

	log.Println("gRPC server is running on 50051")

	if err := grpcServer.Serve(lis); err != nil { // запуск
		log.Fatalf("failed to serve gRPC server: %v", err)
	}
}

func main() {
	go StartGRPCServer()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "catalog"})
	})

	log.Println("catalog service is running in 8082 port")
	if err := http.ListenAndServe(":8082", mux); err != nil {
		log.Fatalf("catalog service failed: %v", err)
	}
}
