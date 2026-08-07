package main

import (
	"context"
	"log"
	"marketplace/catalog/internal/config"
	"marketplace/catalog/internal/repository"
	"marketplace/catalog/internal/service"
	transportGRPC "marketplace/catalog/internal/transport/grpc"
	transportHTTP "marketplace/catalog/internal/transport/http"
	"marketplace/pkg/logger"
	"marketplace/pkg/middleware"
	"marketplace/pkg/response"
	"marketplace/pkg/validator"
	pb "marketplace/proto/catalog"
	"net"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

type CatalogService struct {
	pb.UnimplementedCatalogServiceServer
}

func main() {
	_ = godotenv.Load("catalog/.env")

	// логгер
	log := logger.New()
	log.Info("Starting catalog service")

	// конфиг
	cfg, err := config.LoadENV()
	if err != nil {
		log.Error("failed to load env", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()

	// пул соединений
	pool, err := repository.NewPostgresPool(ctx, cfg.DBUrl, *cfg)
	if err != nil {
		log.Error("failed to connect to DB", "error", err)
		os.Exit(1)
	}

	validator := validator.NewValidator() // валидатор

	repo := repository.NewPostgresRepository(pool, cfg)      // repository
	svc := service.NewService(repo)                          // service
	handler := transportHTTP.NewHandler(svc, log, validator) // handler
	grpcServer := transportGRPC.NewGRPCServer(svc, log)      // grpc server

	go StartGRPCServer(grpcServer) // запуск grpc сервера

	mux := http.NewServeMux()

	// регистрация маршрутов
	mux.HandleFunc("POST /products", handler.CreateProduct)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, http.StatusOK, "service: catalog, status: ok")
	})

	CORS := middleware.NewCORS(cfg.AllowedOrigins)
	handlerWithCORS := CORS.CORSMiddleware(mux)

	httpServer := &http.Server{
		Addr:    ":8082",
		Handler: handlerWithCORS,
	}

	go func() {
		log.Info("Cataalog service is running!")
		if err := httpServer.ListenAndServe(); err != nil {
			log.Error("failed to server HTTP", "error", err)
		}
	}()

	select {}
}

func StartGRPCServer(grpcServer *transportGRPC.GRPCServer) {
	lis, err := net.Listen("tcp", ":50051") // слушаем 50051 tcp порт
	if err != nil {
		log.Fatalf("failed to listen on :50051: %v", err)
		return
	}

	server := grpc.NewServer() // создаем сервер

	pb.RegisterCatalogServiceServer(server, grpcServer) // регаем  catalog в сервере

	log.Println("gRPC server is running on 50051")

	if err := server.Serve(lis); err != nil { // запуск
		log.Fatalf("failed to serve gRPC server: %v", err)
	}
}
