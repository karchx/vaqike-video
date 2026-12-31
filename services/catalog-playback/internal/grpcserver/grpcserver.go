package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"time"

	catalogv1 "github.com/karchx/vaqike/gen/go/vaqike/catalog/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/reflection"

	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type Config struct {
	Addr             string
	ShutdownTimeout  time.Duration
	EnableReflection bool
}

type GrpcServer struct {
	cfg      Config
	logger   *slog.Logger
	srv      *grpc.Server
	health   *health.Server
	stopOnce sync.Once
}

type Services struct {
	CatalogSrv catalogv1.CatalogServiceServer
}

func NewGrpcServer(cfg Config, srvs Services, logger *slog.Logger) *GrpcServer {
	if cfg.ShutdownTimeout <= 0 {
		cfg.ShutdownTimeout = 10 * time.Second
	}

	srv := grpc.NewServer()
	healthSrv := health.NewServer()

	healthpb.RegisterHealthServer(srv, healthSrv)
	catalogv1.RegisterCatalogServiceServer(srv, srvs.CatalogSrv)

	if cfg.EnableReflection {
		reflection.Register(srv)
	}

	return &GrpcServer{
		cfg:    cfg,
		logger: logger,
		srv:    srv,
		health: healthSrv,
	}
}

func (s *GrpcServer) Start(ctx context.Context) error {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		return fmt.Errorf("listen grpc %s: %w", s.cfg.Addr, err)
	}

	serverErrCh := make(chan error, 1)

	go func() {
		s.logger.Info("initialize grpc service", "addr", s.cfg.Addr)
		s.health.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
		s.health.SetServingStatus(catalogv1.CatalogService_ServiceDesc.ServiceName, healthpb.HealthCheckResponse_SERVING)

		if err := s.srv.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			serverErrCh <- err
		}
		close(serverErrCh)
	}()

	select {
	case err := <-serverErrCh:
		s.health.Shutdown()
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.ShutdownTimeout)
		defer cancel()
		shutdownErr := s.Shutdown(shutdownCtx)
		serveErr := <-serverErrCh
		return errors.Join(shutdownErr, serveErr)
	}

}

func (s *GrpcServer) Shutdown(ctx context.Context) error {
	s.stopOnce.Do(func() {
		s.health.Shutdown()
		s.logger.Info("Shutdown services...")
	})

	done := make(chan struct{})
	go func() {
		s.srv.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		s.logger.Warn("gRPC graceful stop timeout out, forcing stop")
		s.srv.Stop()
		return ctx.Err()
	}
}
