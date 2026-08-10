package config

import (
	"fmt"
	"marketplace/pkg/config"
	"os"
	"strings"
)

type Config struct {
	config.DBConfig // встраивание общих настроек бд
	JWTSecret       string
	KafkaBrokers    []string
}

func LoadENV() (*Config, error) {
	cfg := &Config{}

	dbCfg, err := config.LoadDBConfig()
	if err != nil {
		return nil, err
	}

	cfg.DBConfig = dbCfg

	// secret
	cfg.JWTSecret = os.Getenv("JWT_SECRET")
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET isnt set")
	}

	// kafka
	kafkaBrokersStr := os.Getenv("KAFKA_BROKERS")
	if kafkaBrokersStr == "" {
		return nil, fmt.Errorf("KAFKA_BROKERS isnt set")
	}

	cfg.KafkaBrokers = strings.Split(kafkaBrokersStr, ",")

	return cfg, nil
}
