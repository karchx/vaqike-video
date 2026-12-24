package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	catalogv1 "github.com/karchx/vaqike/gen/go/vaqike/catalog/v1"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/karchx/vaqike/services/orchestrator/internal/client"
	"github.com/karchx/vaqike/services/orchestrator/internal/k9s"
	"github.com/karchx/vaqike/services/orchestrator/internal/storage"
	"github.com/karchx/vaqike/services/orchestrator/internal/webhook"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	_shutdownPeriod      = 15 * time.Second
	_readinessDrainDelay = 5 * time.Second
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := run(); err != nil {
		slog.Error("orchestrator exited with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Graceful signal
	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	transcoderImg, storageURL, catalogAddr := os.Getenv("IMAGE_TRANSCODER"), os.Getenv("STORAGE_URL"), os.Getenv("CATALOG_GRPC_ADDR")
	if transcoderImg == "" || storageURL == "" || catalogAddr == "" {
		return fmt.Errorf("missing required env vars: IMAGE_TRANSCODER, STORAGE_URL, or CATALOG_GRPC_ADDR")
	}

	grpcConn, err := grpc.NewClient(catalogAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("failed to create catalog grpc client: %w", err)
	}

	defer func() {
		slog.Info("closing gRPC connection")
		_ = grpcConn.Close()
	}()
	minioEndpoint, secretKey, accessKey := os.Getenv("MINIO_ENDPOINT"), os.Getenv("SECRET_KEY"), os.Getenv("ACCESS_KEY")
	minioClient, err := storage.NewMinioStorage(minioEndpoint, accessKey, secretKey, false)

	// Get client catalog and RPC methods
	catalogClient := catalogv1.NewCatalogServiceClient(grpcConn)
	catalogRepo := client.NewCatalogClient(minioClient, catalogClient)

	jobBuilder, err := k9s.New()
	if err != nil {
		return fmt.Errorf("Failed to init job builder %w\n.", err)
	}

	var isShuttingDown atomic.Bool
	webHook := webhook.New(jobBuilder, catalogRepo, transcoderImg, storageURL)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(12 * time.Second))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("alive"))
	})

	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if isShuttingDown.Load() {
			http.Error(w, "shutting down", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready"))
	})

	r.Post("/webhook/minio", webHook.HandlerHook)

	// Ensure in-flight requests aren't cancelled immediately on SIGTERM

	ongoingCtx, stopOngoing := context.WithCancel(context.Background())
	httpSrv := &http.Server{
		Addr:              ":8080",
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		BaseContext: func(_ net.Listener) context.Context {
			return ongoingCtx
		},
	}
	var wg sync.WaitGroup
	serverErrCh := make(chan error, 1)

	// Goroutine 1: HTTP Server
	wg.Add(1)
	go func() {
		defer wg.Done()
		slog.Info("HTTP server starting", "addr", httpSrv.Addr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrCh <- fmt.Errorf("http server failed: %w", err)
		}
	}()

	wg.Add(1)
	namespace := "vaqike"
	go func() {
		defer wg.Done()
		slog.Info("K8s Job watcher starting", "namespace", namespace)
		onFinished := catalogRepo.OnJobFinished
		if err := k9s.WatchTranscoderJobs(ongoingCtx, jobBuilder.Clientset(), namespace, onFinished); err != nil {
			serverErrCh <- fmt.Errorf("k8s watcher failed: %w", err)
		}
	}()

	select {
	case <-rootCtx.Done():
		slog.Info("received shutdown signal, initiating graceful shutdown")
	case err := <-serverErrCh:
		stop()
		stopOngoing()
		wg.Wait()
		return err
	}

	isShuttingDown.Store(true)
	stop()
	slog.Info("readiness probe disabled, waiting for traffic drain", "delay", _readinessDrainDelay)
	time.Sleep(_readinessDrainDelay)

	slog.Info("shutting down HTTP server", "timeout", _shutdownPeriod)
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), _shutdownPeriod)
	defer cancelShutdown()

	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		slog.Warn("graceful HTTP shutdown timed out, cancelling in-flight contexts", "error", err)
	}

	stopOngoing()

	wg.Wait()
	slog.Info("orchestrator shut down cleanly")
	return nil
}
