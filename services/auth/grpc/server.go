package grpc

import (
	"context"
	"fmt"

	authv1 "github.com/fedlify/fedlify-backend/gen/go/auth/v1"
	"github.com/fedlify/fedlify-backend/internal/pkg/logger"
	"github.com/fedlify/fedlify-backend/services/auth/internal/domain"
	"github.com/fedlify/fedlify-backend/services/auth/internal/usecase"
)

// Server implements the generated AuthServiceServer.
type Server struct {
	authv1.AuthServiceServer
	svc *usecase.Service
}

// NewServer constructs the gRPC server.
func NewServer(svc *usecase.Service) *Server {
	return &Server{svc: svc}
}

// LoginURL returns a mock Google OAuth login URL for bootstrap environments.
func (s *Server) LoginURL(ctx context.Context, req *authv1.LoginURLRequest) (*authv1.LoginURLResponse, error) {
	log := logger.FromContext(ctx)
	log.Info("issuing login url", "redirect", req.RedirectUri)
	return &authv1.LoginURLResponse{Url: fmt.Sprintf("https://accounts.google.com/o/oauth2/v2/auth?redirect_uri=%s", req.RedirectUri)}, nil
}

// OAuthCallback issues JWT tokens for the dev user.
func (s *Server) OAuthCallback(ctx context.Context, _ *authv1.OAuthCallbackRequest) (*authv1.TokenPair, error) {
	user := domain.User{ID: "dev-user", Email: "dev@example.com", Name: "Dev User", Provider: "google"}
	access, refresh, err := s.svc.IssueTokens(ctx, user)
	if err != nil {
		return nil, err
	}
	return &authv1.TokenPair{AccessToken: access, RefreshToken: refresh, ExpiresIn: int64(s.svc.Config().TokenTTL.Seconds())}, nil
}

// WhoAmI returns the static dev user.
func (s *Server) WhoAmI(ctx context.Context, _ *authv1.WhoAmIRequest) (*authv1.WhoAmIResponse, error) {
	user := &authv1.UserProfile{Id: "dev-user", Email: "dev@example.com", Name: "Dev User", Provider: "google"}
	return &authv1.WhoAmIResponse{User: user}, nil
}
