package main

import (
	"context"
	"encoding/json"
	"marketplace/auth/internal/config"
	"marketplace/auth/internal/repository"
	"marketplace/auth/internal/service"
	"marketplace/auth/internal/transport"
	"marketplace/pkg/auth"
	"marketplace/pkg/logger"
	"marketplace/pkg/postgres"
	"marketplace/pkg/validator"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load("./auth/.env")

	// Создание логгера
	log := logger.New()
	log.Info("Запуск приложения")

	// Чтение конфига
	cfg, err := config.LoadENV()
	if err != nil {
		log.Error("Ошибка загрузки конфига", "error", err)
		os.Exit(1)
	}

	// === Подключение к БД ===

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	dbPool, err := postgres.NewPool(ctx, cfg.DBConfig)
	if err != nil {
		log.Error("Ошибка подключение к БД", "error", err)
		os.Exit(1)
	}

	defer dbPool.Close()
	log.Info("Успешное подключение к БД")

	// Валидатор
	v := validator.NewValidator()

	// ================ AUTH ===================== //
	// === Внедрение зависимостей ===

	// Репозиторий
	authRepo := repository.NewAuthRepository(dbPool)

	// Менеджеры
	tokenManager := auth.NewJWTmanager(cfg.JWT.Secret)
	refreshmanager := service.NewRefreshManager()

	// Сервис

	authService := service.NewAuthService(
		authRepo,
		authRepo,
		tokenManager,
		refreshmanager,
		cfg,
		log,
	)

	// middleware
	authMiddleware := auth.NewAuthMiddleware(tokenManager)

	authHandler := transport.NewAuthHandler(authService, log, v)
	// ======== РОУТИНГ ============ //
	mux := http.NewServeMux()

	// публичные
	mux.HandleFunc("POST /register", authHandler.Register)
	mux.HandleFunc("POST /login", authHandler.Login)
	mux.HandleFunc("POST /refresh", authHandler.Refresh)
	mux.HandleFunc("POST /logout", authHandler.Logout)

	// защищенные
	mux.Handle("POST /logout-all", authMiddleware.Handle(http.HandlerFunc(authHandler.LogoutAll)))

	// swagger ui mux.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	// фронт
	// mux.Handle("/", http.FileServer(http.Dir("./web")))

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "auth"})
	})

	go func() {
		log.Info("HTTP сервер запущен", "address", "http://localhost:8081")
		if err := http.ListenAndServe(":8081", mux); err != nil && err != http.ErrServerClosed {
			log.Error("Ошибка работы сервера", "error", err)
			os.Exit(1)
		}
	}()

	select {}

	/*
		// graceful shutdown
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

		<-quit
		log.Info("Сигнал остановки сервера")

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)

		defer shutdownCancel()

		if err := http.Shutdown(shutdownCtx); err != nil {
			log.Error("Сервер принудительно остановлен", "error", err)
		}

		log.Info("Приложение остановлено") */
}
