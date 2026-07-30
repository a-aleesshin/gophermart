// Package httpserver — generic HTTP-инфраструктура: сервер с graceful
// shutdown, middleware (Recover, RequestLogger, Gzip), единый JSON-конверт
// ошибок и переносчик актора в request-контексте.
package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

const shutdownTimeout = 10 * time.Second

// Server — HTTP-сервер с консервативными таймаутами и graceful shutdown.
type Server struct {
	server *http.Server
	log    *slog.Logger
}

// New собирает сервер поверх готового handler'а.
func New(address string, handler http.Handler, log *slog.Logger) *Server {
	return &Server{
		server: &http.Server{
			Addr:              address,
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
		log: log,
	}
}

// Run слушает адрес до отмены ctx, затем гасит сервер с таймаутом 10 секунд.
func (s *Server) Run(ctx context.Context) error {
	listenErr := make(chan error, 1)

	go func() {
		s.log.Info("http-сервер запущен", "address", s.server.Addr)

		if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			listenErr <- err
		}

		close(listenErr)
	}()

	select {
	case err := <-listenErr:
		return err

	case <-ctx.Done():
		s.log.Info("останавливаем http-сервер")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		return s.server.Shutdown(shutdownCtx)
	}
}
