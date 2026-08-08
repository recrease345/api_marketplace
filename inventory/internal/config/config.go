package config

import (
	"fmt"
	"marketplace/pkg/config"
	"os"
	"strings"
)

type Config struct {
	config.DBConfig
	KafkaBrokers []string
}

func LoadENV() (*Config, error) {
	cfg := &Config{}

	dbConfig, err := config.LoadDBConfig()
	if err != nil {
		return nil, err
	}
	cfg.DBConfig = dbConfig

	// брокеры кафки
	kafkaBrokersStr := os.Getenv("KAFKA_BROKERS")
	if kafkaBrokersStr == "" {
		return nil, fmt.Errorf("KAFKA_BROKERS isnt set")
	}
	cfg.KafkaBrokers = strings.Split(kafkaBrokersStr, ",")

	return cfg, nil
}
