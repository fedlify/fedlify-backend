package logger

import (
	"context"
	"log/slog"
	"os"

	"github.com/fedlify/fedlify-backend/internal/pkg/config"
)

// New creates a slog Logger configured for the provided config.
func New(cfg *config.AppConfig) *slog.Logger {
	level := new(slog.LevelVar)
	switch cfg.LogLevel {
	case "debug":
		level.Set(slog.LevelDebug)
	case "warn":
		level.Set(slog.LevelWarn)
	case "error":
		level.Set(slog.LevelError)
	default:
		level.Set(slog.LevelInfo)
	}
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	return slog.New(h).With("service", cfg.ServiceName)
}

// WithContext returns a context that includes the logger for retrieval downstream.
func WithContext(ctx context.Context, log *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, log)
}

// FromContext extracts a slog.Logger from the context or returns a default one.
func FromContext(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, nil))
}

type ctxKey struct{}
