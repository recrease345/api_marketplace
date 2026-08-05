package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	MaxConns int32
	MinConns int32
	DBUrl    string
}

func LoadENV() (*Config, error) {
	cfg := &Config{}

	// MaxConns

	maxConnsStr := os.Getenv("MAX_CONNS")
	if maxConnsStr == "" {
		maxConnsStr = "10"
	}

	maxConns, err := strconv.ParseInt(maxConnsStr, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid MAX_CONNS: %w", err)
	}

	cfg.MaxConns = int32(maxConns)

	// MinConns
	minConnsStr := os.Getenv("MIN_CONNS")
	if minConnsStr == "" {
		minConnsStr = "2"
	}

	minConns, err := strconv.ParseInt(minConnsStr, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid MIN_CONNS: %w", err)
	}

	cfg.MinConns = int32(minConns)

	// DBUrl
	cfg.DBUrl = os.Getenv("DB_URL")
	if cfg.DBUrl == "" {
		return nil, fmt.Errorf("DB_URL isnt set")
	}

	return cfg, nil
}
