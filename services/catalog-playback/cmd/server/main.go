package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/karchx/vaqike/services/catalog-playback/internal/grpcserver"
	"github.com/karchx/vaqike/services/catalog-playback/internal/httpserver"
	"github.com/karchx/vaqike/services/catalog-playback/internal/service"
	"github.com/karchx/vaqike/services/catalog-playback/internal/storage"
	"github.com/karchx/vaqike/services/catalog-playback/internal/vaqikedb"
	"golang.org/x/sync/errgroup"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, logger); err != nil {
		logger.Error("Fatal error in service", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	dbPool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("Error connection to posgres DB %w", err)
	}

	if err := dbPool.Ping(ctx); err != nil {
		return fmt.Errorf("Ping error to db %w", err)
	}
	defer dbPool.Close()
	db := vaqikedb.New(dbPool)

	minioEndpoint, secretKey, accessKey := os.Getenv("MINIO_ENDPOINT"), os.Getenv("SECRET_KEY"), os.Getenv("ACCESS_KEY")
	minioClient, err := storage.NewMinio(minioEndpoint, accessKey, secretKey, false)
	if err != nil {
		return fmt.Errorf("Error connection to MINIO %w", err)
	}

	episodesService := service.NewEpisodesService(db, minioClient, logger)
	catalogService := service.NewCatalogService(db, minioClient, logger)
	handlers := httpserver.NewHandlers(catalogService)

	grpcSrv := grpcserver.NewGrpcServer(grpcserver.Config{
		Addr:             ":50051",
		ShutdownTimeout:  10 * time.Second,
		EnableReflection: os.Getenv("APP_ENV") != "prod",
	}, grpcserver.Services{EpisodeSrv: episodesService}, logger)

	httpSrv := httpserver.NewHttpServer(httpserver.Config{
		Addr:           ":3000",
		ShutdownPeriod: 15 * time.Second,
	}, handlers, logger)

	g, gCtx := errgroup.WithContext(ctx)
	g.Go(func() error {
		return grpcSrv.Start(gCtx)
	})
	g.Go(func() error {
		return httpSrv.Start(gCtx)
	})

	return g.Wait()
}
