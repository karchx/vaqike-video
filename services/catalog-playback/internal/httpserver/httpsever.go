package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
)

type Config struct {
	Addr           string
	ShutdownPeriod time.Duration
}

type HttpServer struct {
	cfg      Config
	logger   *slog.Logger
	srv      *http.Server
	stopOnce sync.Once
}

func NewHttpServer(cfg Config, handler *Handlers, logger *slog.Logger) *HttpServer {
	r := chi.NewRouter()
	handler.RegisterRoutes(r)

	srv := &http.Server{
		Addr:         cfg.Addr,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &HttpServer{
		cfg:    cfg,
		logger: logger,
		srv:    srv,
	}
}

func (s *HttpServer) Start(ctx context.Context) error {
	serverErrCh := make(chan error, 1)

	go func() {
		s.logger.Info("HTTP server starting", "addr", s.cfg.Addr)
		if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrCh <- fmt.Errorf("http server failed: %w", err)
		}
		close(serverErrCh)
	}()

	select {
	case err := <-serverErrCh:
		s.srv.Shutdown(ctx)
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.ShutdownPeriod)
		defer cancel()
		shutdownErr := s.Shutdown(shutdownCtx)
		serveErr := <-serverErrCh
		return errors.Join(shutdownErr, serveErr)
	}
}

func (s *HttpServer) Shutdown(ctx context.Context) error {
	var shutdownErr error
	s.stopOnce.Do(func() {
		s.logger.Info("Shutdown http server...")
		err := s.srv.Shutdown(ctx)
		if err != nil {
			s.logger.Warn("HTTP graceful shutdown failed, forcing close", "err", err)
			closeErr := s.srv.Close()
			shutdownErr = errors.Join(err, closeErr)
			return
		}
		shutdownErr = nil
	})

	return shutdownErr
}
