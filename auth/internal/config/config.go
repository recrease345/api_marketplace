package config

import (
	"fmt"
	"marketplace/pkg/config"
	"os"
	"time"
)

// конфиг всего приложения
type Config struct {
	config.DBConfig
	JWT JWTconfig
}

// конфиг jwt токенов
type JWTconfig struct {
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	Secret          string
}

// load читает переменные окружения и собирает в конфиг
func LoadENV() (*Config, error) {
	cfg := &Config{}

	dbCfg, err := config.LoadDBConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load db config: %w", err)
	}

	cfg.DBConfig = dbCfg

	// Парсим строковые переменные
	cfg.JWT.Secret = os.Getenv("JWT_SECRET")

	if cfg.JWT.Secret == "" {
		return nil, fmt.Errorf("Secret isnt set")
	}

	// Парсим ttlки

	accessTTL, err := time.ParseDuration(os.Getenv("ACCESS_TOKEN_TTL"))
	if err != nil {
		return nil, fmt.Errorf("invalid ACCESS_TOKEN_TTL: %w", err)
	}

	cfg.JWT.AccessTokenTTL = accessTTL

	refreshTTL, err := time.ParseDuration(os.Getenv("REFRESH_TOKEN_TTL"))
	if err != nil {
		return nil, fmt.Errorf("invalid REFRESH_TOKEN_TTL: %w", err)
	}

	cfg.JWT.RefreshTokenTTL = refreshTTL

	return cfg, nil
}
