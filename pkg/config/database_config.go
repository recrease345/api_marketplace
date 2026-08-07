package config

import (
	"fmt"
	"os"
	"strconv"
)

// общие настройки для подключения к Postgres
type DBConfig struct {
	MaxConns int32
	MinConns int32
	DBUrl    string
}

func LoadDBConfig() (DBConfig, error) {
	cfg := DBConfig{}

	maxConnsStr := os.Getenv("MAX_CONNS")
	if maxConnsStr == "" {
		maxConnsStr = "10"
	}
	maxConns, err := strconv.ParseInt(maxConnsStr, 10, 32)
	if err != nil {
		return cfg, fmt.Errorf("invalid MAX_CONNS: %w", err)
	}
	cfg.MaxConns = int32(maxConns)

	minConnsStr := os.Getenv("MIN_CONNS")
	if minConnsStr == "" {
		minConnsStr = "2"
	}
	minConns, err := strconv.ParseInt(minConnsStr, 10, 32)
	if err != nil {
		return cfg, fmt.Errorf("invalid MIN_CONNS: %w", err)
	}
	cfg.MinConns = int32(minConns)

	cfg.DBUrl = os.Getenv("DB_URL")
	if cfg.DBUrl == "" {
		return cfg, fmt.Errorf("DB_URL isnt set")
	}

	return cfg, nil
}
