package main

import (
	"context"
	"log"

	authv1 "github.com/fedlify/fedlify-backend/gen/go/auth/v1"
	"github.com/fedlify/fedlify-backend/internal/pkg/authmw"
	"github.com/fedlify/fedlify-backend/internal/pkg/config"
	"github.com/fedlify/fedlify-backend/internal/pkg/logger"
	otelinit "github.com/fedlify/fedlify-backend/internal/pkg/otel"
	"github.com/fedlify/fedlify-backend/internal/pkg/rpc"
	"github.com/fedlify/fedlify-backend/internal/pkg/server"
	grpcserver "github.com/fedlify/fedlify-backend/services/auth/grpc"
	adapter "github.com/fedlify/fedlify-backend/services/auth/internal/adapter"
	"github.com/fedlify/fedlify-backend/services/auth/internal/usecase"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load(ctx)
	if err != nil {
		log.Fatalf("config load: %v", err)
	}
	logr := logger.New(cfg)
	ctx = logger.WithContext(ctx, logr)
	tp, err := otelinit.InitTracer(ctx, cfg.ServiceName, cfg.TraceEndpoint)
	if err != nil {
		log.Fatalf("otel init: %v", err)
	}
	defer func() { _ = tp.Shutdown(ctx) }()

	repo := adapter.NewMemoryRepository()
	svc := usecase.New(repo, cfg)
	serverOpts := []rpc.ServerOption{rpc.UnaryInterceptor(authmw.UnaryServerInterceptor([]byte(cfg.JWTSigningKey)))}
	grpcSrv, err := server.NewGRPCServer(cfg.GRPCPort, serverOpts...)
	if err != nil {
		log.Fatalf("grpc listen: %v", err)
	}
	authServer := grpcserver.NewServer(svc)
	authv1.RegisterAuthServiceServer(grpcSrv.Server, authServer)
	logr.Info("auth service starting", "port", cfg.GRPCPort)
	if err := grpcSrv.Start(); err != nil {
		log.Fatalf("grpc serve: %v", err)
	}
}
