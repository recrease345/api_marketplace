package main

import (
	"context"
	"encoding/json"
	"marketplace/orders/internal/config"
	"marketplace/orders/internal/kafka"
	"marketplace/orders/internal/repository"
	"marketplace/orders/internal/service"
	transportGRPC "marketplace/orders/internal/transport/grpc"
	transportHTTP "marketplace/orders/internal/transport/http"
	"marketplace/pkg/auth"
	"marketplace/pkg/logger"
	"marketplace/pkg/postgres"
	"marketplace/pkg/tracer"
	"marketplace/pkg/validator"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	_ = godotenv.Load("orders/.env")

	// log
	log := logger.New()
	log.Info("Starting orders service...")

	cfg, err := config.LoadENV()
	if err != nil {
		log.Error("failed to load env", "error", err)
		os.Exit(1)
	}

	// context
	ctx := context.Background()

	// db pool
	pool, err := postgres.NewPool(ctx, cfg.DBConfig)
	if err != nil {
		log.Error("failed to connect to db", "error", err)
		os.Exit(1)
	}

	defer pool.Close()

	// grpc client
	grpcConn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()))
	if err != nil {
		log.Error("failed to connect to catalog grpc", "error", err)
		os.Exit(1)
	}

	defer grpcConn.Close()
	catalogClient := transportGRPC.NewCatalogGRPCClient(grpcConn, log)

	// kafka producer
	producer := kafka.NewKafkaProducer(cfg.KafkaBrokers, log)
	defer producer.Close()

	// kafka consumer
	consumer := kafka.NewConsumer(cfg.KafkaBrokers, log)
	defer consumer.Close()

	// validator
	v := validator.NewValidator()

	// DI
	repo := repository.NewPostgresRepository(pool)
	svc := service.NewService(repo, catalogClient, producer, log)
	handler := transportHTTP.NewHandler(svc, log, v)

	tracerShutdown := tracer.InitTracer("orders-service")
	defer tracerShutdown(ctx)

	go func() {
		log.Info("Consumer started!")
		consumer.Start(ctx, svc)
	}()

	// token manager
	tokenmanager := auth.NewJWTmanager(cfg.JWTSecret)
	authMW := auth.NewAuthMiddleware(tokenmanager)

	// роутинг
	mux := http.NewServeMux()

	mux.Handle("POST /orders", authMW.Handle(http.HandlerFunc(handler.CreateOrder)))

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "orders"})
	})

	tracedMux := otelhttp.NewHandler(mux, "http-server")

	go func() {
		log.Info("Orders server running on 8083")
		if err := http.ListenAndServe(":8083", tracedMux); err != nil {
			log.Error("failed to serve http!", "error", err)
		}
	}()

	select {}
}
