package logger

import (
	"log/slog"
	"os"
)

func New() *slog.Logger {
	// Уровень логирования
	options := slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	// Создаем текстовый логгер
	handler := slog.NewTextHandler(os.Stdout, &options)
	logger := slog.New(handler)

	// выставляем глобальный логгер
	slog.SetDefault(logger)

	return logger
}
