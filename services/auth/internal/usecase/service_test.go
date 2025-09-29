package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/fedlify/fedlify-backend/internal/pkg/config"
	"github.com/fedlify/fedlify-backend/services/auth/internal/adapter"
	"github.com/fedlify/fedlify-backend/services/auth/internal/domain"
)

func testConfig() *config.AppConfig {
	return &config.AppConfig{
		ServiceName:     "auth-test",
		JWTSigningKey:   "secret",
		TokenTTL:        time.Minute,
		RefreshTokenTTL: time.Hour,
	}
}

func TestIssueTokensPersistsUser(t *testing.T) {
	repo := adapter.NewMemoryRepository()
	svc := New(repo, testConfig())
	ctx := context.Background()
	user := domain.User{ID: "abc", Email: "a@example.com"}
	if _, _, err := svc.IssueTokens(ctx, user); err != nil {
		t.Fatalf("issue tokens: %v", err)
	}
	if _, err := repo.GetOrCreateUser(ctx, user); err != nil {
		t.Fatalf("get user: %v", err)
	}
}

func TestRefreshAccessToken(t *testing.T) {
	repo := adapter.NewMemoryRepository()
	svc := New(repo, testConfig())
	ctx := context.Background()
	user := domain.User{ID: "abc", Email: "a@example.com"}
	_, refresh, err := svc.IssueTokens(ctx, user)
	if err != nil {
		t.Fatalf("issue tokens: %v", err)
	}
	if _, err := svc.RefreshAccessToken(ctx, user, refresh); err != nil {
		t.Fatalf("refresh: %v", err)
	}
}

func TestRefreshAccessTokenFailsForUnknown(t *testing.T) {
	repo := adapter.NewMemoryRepository()
	svc := New(repo, testConfig())
	ctx := context.Background()
	user := domain.User{ID: "abc", Email: "a@example.com"}
	if _, err := svc.RefreshAccessToken(ctx, user, "bad"); err == nil {
		t.Fatal("expected error")
	}
}

func TestRevokeRefresh(t *testing.T) {
	repo := adapter.NewMemoryRepository()
	svc := New(repo, testConfig())
	ctx := context.Background()
	user := domain.User{ID: "abc", Email: "a@example.com"}
	_, refresh, err := svc.IssueTokens(ctx, user)
	if err != nil {
		t.Fatalf("issue tokens: %v", err)
	}
	if err := svc.RevokeRefresh(ctx, user.ID, refresh); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if err := svc.RevokeRefresh(ctx, user.ID, refresh); err != nil {
		t.Fatalf("revoke idempotent: %v", err)
	}
}

func TestConfigAccessor(t *testing.T) {
	repo := adapter.NewMemoryRepository()
	svc := New(repo, testConfig())
	if svc.Config().ServiceName != "auth-test" {
		t.Fatalf("unexpected service name")
	}
}
