package config

import (
	"context"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(context.Background())
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.ServiceName != "fedlify-service" {
		t.Fatalf("unexpected service name: %s", cfg.ServiceName)
	}
	if cfg.TokenTTL <= 0 {
		t.Fatalf("expected token ttl to be set")
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("SERVICE_NAME", "custom")
	t.Setenv("GRPC_PORT", "1234")
	cfg, err := Load(context.Background())
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.ServiceName != "custom" {
		t.Fatalf("expected override, got %s", cfg.ServiceName)
	}
	if cfg.GRPCPort != 1234 {
		t.Fatalf("expected port override, got %d", cfg.GRPCPort)
	}
}
