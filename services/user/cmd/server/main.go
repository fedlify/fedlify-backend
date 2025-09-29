package main

import (
	"context"
	"log"

	"github.com/fedlify/fedlify-backend/internal/pkg/config"
	"github.com/fedlify/fedlify-backend/internal/pkg/logger"
	"github.com/fedlify/fedlify-backend/internal/pkg/pagination"
	"github.com/fedlify/fedlify-backend/services/user/internal/adapter"
	"github.com/fedlify/fedlify-backend/services/user/internal/usecase"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load(ctx)
	if err != nil {
		log.Fatalf("user config: %v", err)
	}
	logr := logger.New(cfg)
	repo := adapter.NewMemoryRepository()
	svc := usecase.New(repo)
	if _, err := svc.List(ctx, pagination.Params{Page: 1, PageSize: 10}); err != nil {
		logr.Error("user list failed", "error", err)
	}
	logr.Info("user service ready")
}
