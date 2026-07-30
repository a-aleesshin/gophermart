// Package logger — сборка структурированного slog-логгера сервиса.
package logger

import (
	"log/slog"
	"os"
)

// New возвращает JSON-логгер в stdout с заданным минимальным уровнем.
func New(level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
}
