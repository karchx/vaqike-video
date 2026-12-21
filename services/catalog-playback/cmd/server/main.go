package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	catalogv1 "github.com/karchx/vaqike/gen/go/vaqike/catalog/v1"
	"github.com/karchx/vaqike/services/catalog-playback/internal/service"
	"github.com/karchx/vaqike/services/catalog-playback/internal/storage"
	"github.com/karchx/vaqike/services/catalog-playback/internal/vaqikedb"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/reflection"

	healthpb "google.golang.org/grpc/health/grpc_health_v1"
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

	catalogService := service.NewCatalogService(db, minioClient, logger)

	grpcSrv := grpc.NewServer()
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcSrv, healthServer)
	catalogv1.RegisterCatalogServiceServer(grpcSrv, catalogService)

	if os.Getenv("APP_ENV") != "prod" {
		reflection.Register(grpcSrv)
	}

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			return err
		}
		logger.Info("initialize grpc service", "addr", "50051")
		healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
		healthServer.SetServingStatus(catalogv1.CatalogService_ServiceDesc.ServiceName, healthpb.HealthCheckResponse_SERVING)

		return grpcSrv.Serve(lis)
	})

	g.Go(func() error {
		<-gCtx.Done()
		healthServer.Shutdown()
		logger.Info("Shutdown services...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		grpcDone := make(chan struct{})
		go func() {
			grpcSrv.GracefulStop()
			close(grpcDone)
		}()

		select {
		case <-grpcDone:
		case <-shutdownCtx.Done():
			logger.Warn("gRPC graceful stop timeout out, forcing stop")
			grpcSrv.Stop()
		}
		return nil
	})

	return g.Wait()
}
