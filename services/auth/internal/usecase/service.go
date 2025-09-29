package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/fedlify/fedlify-backend/internal/pkg/config"
	"github.com/fedlify/fedlify-backend/internal/pkg/jwtutil"
	"github.com/fedlify/fedlify-backend/services/auth/internal/domain"
)

type AuthRepository interface {
	GetOrCreateUser(ctx context.Context, user domain.User) (domain.User, error)
	StoreRefreshToken(ctx context.Context, userID, token string, expiresAt time.Time) error
	ValidateRefreshToken(ctx context.Context, userID, token string) error
	RevokeRefreshToken(ctx context.Context, userID, token string) error
}

type Service struct {
	repo       AuthRepository
	cfg        *config.AppConfig
	signingKey []byte
}

func New(repo AuthRepository, cfg *config.AppConfig) *Service {
	return &Service{repo: repo, cfg: cfg, signingKey: []byte(cfg.JWTSigningKey)}
}

func (s *Service) Config() *config.AppConfig {
	return s.cfg
}

func (s *Service) IssueTokens(ctx context.Context, user domain.User) (access string, refresh string, err error) {
	if _, err := s.repo.GetOrCreateUser(ctx, user); err != nil {
		return "", "", fmt.Errorf("auth: get user: %w", err)
	}
	now := time.Now()
	accessClaims := map[string]interface{}{
		"sub":   user.ID,
		"email": user.Email,
		"name":  user.Name,
		"exp":   now.Add(s.cfg.TokenTTL).Unix(),
	}
	access, err = jwtutil.SignHS256(accessClaims, s.signingKey)
	if err != nil {
		return "", "", fmt.Errorf("auth: sign access token: %w", err)
	}
	refreshBytes := make([]byte, 32)
	if _, err := rand.Read(refreshBytes); err != nil {
		return "", "", fmt.Errorf("auth: refresh entropy: %w", err)
	}
	refresh = base64.RawURLEncoding.EncodeToString(refreshBytes)
	if err := s.repo.StoreRefreshToken(ctx, user.ID, refresh, now.Add(s.cfg.RefreshTokenTTL)); err != nil {
		return "", "", fmt.Errorf("auth: store refresh: %w", err)
	}
	return access, refresh, nil
}

func (s *Service) RefreshAccessToken(ctx context.Context, user domain.User, refresh string) (string, error) {
	if err := s.repo.ValidateRefreshToken(ctx, user.ID, refresh); err != nil {
		return "", fmt.Errorf("auth: validate refresh: %w", err)
	}
	claims := map[string]interface{}{
		"sub":   user.ID,
		"email": user.Email,
		"name":  user.Name,
		"exp":   time.Now().Add(s.cfg.TokenTTL).Unix(),
	}
	return jwtutil.SignHS256(claims, s.signingKey)
}

func (s *Service) RevokeRefresh(ctx context.Context, userID, refresh string) error {
	return s.repo.RevokeRefreshToken(ctx, userID, refresh)
}
