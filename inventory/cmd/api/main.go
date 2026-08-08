package main

import (
	"context"
	"encoding/json"
	"marketplace/inventory/internal/config"
	"marketplace/inventory/internal/kafka"
	"marketplace/inventory/internal/repository"
	"marketplace/inventory/internal/service"
	"marketplace/pkg/logger"
	"marketplace/pkg/postgres"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// main env
	_ = godotenv.Load("./inventory/.env")

	// log
	log := logger.New()

	// cfg
	cfg, err := config.LoadENV()
	if err != nil {
		log.Error("failed to load env", "error", err)
		os.Exit(1)
	}

	ctx := context.Background() // ctx

	// db pool
	pool, err := postgres.NewPool(ctx, cfg.DBConfig)
	if err != nil {
		log.Error("failed to connect to db", "error", err)
		os.Exit(1)
	}

	defer pool.Close()

	// kafka =
	consumer := kafka.NewConsumer(cfg.KafkaBrokers, log)
	defer consumer.Close()
	producer := kafka.NewProducer(cfg.KafkaBrokers, log)
	defer producer.Close()

	repo := repository.NewPostgresRepository(pool)
	svc := service.NewService(repo, producer, log)

	go func() {
		log.Info("Kafka order consumer started")
		consumer.StartOrderConsumer(ctx, svc)
	}()

	go func() {
		log.Info("Kafka product consumer started")
		consumer.StartProductConsumer(ctx, svc)
	}()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "inventory"})
	})

	log.Info("inventory service is running in 8084 port")
	if err := http.ListenAndServe(":8084", mux); err != nil {
		log.Error("inventory service failed", "error", err)
	}
}
