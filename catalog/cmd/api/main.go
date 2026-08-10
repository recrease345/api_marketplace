package main

import (
	"context"
	"log"
	"marketplace/catalog/internal/config"
	"marketplace/catalog/internal/kafka"
	"marketplace/catalog/internal/repository"
	"marketplace/catalog/internal/service"
	transportGRPC "marketplace/catalog/internal/transport/grpc"
	transportHTTP "marketplace/catalog/internal/transport/http"
	"marketplace/pkg/auth"
	"marketplace/pkg/logger"
	"marketplace/pkg/postgres"
	"marketplace/pkg/response"
	"marketplace/pkg/tracer"
	"marketplace/pkg/validator"
	pb "marketplace/proto/catalog"
	"net"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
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
	pool, err := postgres.NewPool(ctx, cfg.DBConfig)
	if err != nil {
		log.Error("failed to connect to DB", "error", err)
		os.Exit(1)
	}

	defer pool.Close()

	validator := validator.NewValidator() // валидатор

	// kafka
	producer := kafka.NewKafkaProducer(cfg.KafkaBrokers, log)
	defer producer.Close()

	repo := repository.NewPostgresRepository(pool, cfg)      // repository
	svc := service.NewService(repo, producer, log)           // service
	handler := transportHTTP.NewHandler(svc, log, validator) // handler
	grpcServer := transportGRPC.NewGRPCServer(svc, log)      // grpc server

	tracerShutdown := tracer.InitTracer("catalog-service")
	defer tracerShutdown(ctx)

	go StartGRPCServer(grpcServer) // запуск grpc сервера

	// token manager
	tokenmanager := auth.NewJWTmanager(cfg.JWTSecret)
	authMW := auth.NewAuthMiddleware(tokenmanager)

	mux := http.NewServeMux()

	// регистрация маршрутов
	mux.Handle("POST /products", authMW.Handle(http.HandlerFunc(handler.CreateProduct)))

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, http.StatusOK, "service: catalog, status: ok")
	})

	tracedMux := otelhttp.NewHandler(mux, "http-server")

	go func() {
		log.Info("Cataalog service is running!")
		if err := http.ListenAndServe(":8082", tracedMux); err != nil {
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

	server := grpc.NewServer(grpc.StatsHandler(otelgrpc.NewServerHandler())) // создаем сервер

	pb.RegisterCatalogServiceServer(server, grpcServer) // регаем  catalog в сервере

	log.Println("gRPC server is running on 50051")

	if err := server.Serve(lis); err != nil { // запуск
		log.Fatalf("failed to serve gRPC server: %v", err)
	}
}
