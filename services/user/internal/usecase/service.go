package usecase

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/fedlify/fedlify-backend/internal/pkg/pagination"
	"github.com/fedlify/fedlify-backend/services/user/internal/domain"
)

// Repository persists user profiles.
type Repository interface {
	Save(ctx context.Context, user domain.User) error
	Get(ctx context.Context, id string) (domain.User, error)
	List(ctx context.Context) ([]domain.User, error)
}

// Service provides user profile operations.
type Service struct {
	repo Repository
}

// New constructs a Service.
func New(repo Repository) *Service { return &Service{repo: repo} }

// UpdateProfile mutates name and avatar fields.
func (s *Service) UpdateProfile(ctx context.Context, id, name, avatar string) (domain.User, error) {
	user, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("user: get: %w", err)
	}
	if name != "" {
		user.Name = name
	}
	if avatar != "" {
		user.Avatar = avatar
	}
	if err := s.repo.Save(ctx, user); err != nil {
		return domain.User{}, fmt.Errorf("user: save: %w", err)
	}
	return user, nil
}

// List returns users sorted by creation time.
func (s *Service) List(ctx context.Context, params pagination.Params) ([]domain.User, error) {
	params = params.Normalize()
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("user: list: %w", err)
	}
	sort.Slice(users, func(i, j int) bool { return users[i].CreatedAt.Before(users[j].CreatedAt) })
	start := int((params.Page - 1) * params.PageSize)
	if start >= len(users) {
		return []domain.User{}, nil
	}
	end := start + int(params.PageSize)
	if end > len(users) {
		end = len(users)
	}
	return users[start:end], nil
}

// EnsureRepository enforces that repo is provided.
func EnsureRepository(repo Repository) error {
	if repo == nil {
		return errors.New("user repository is required")
	}
	return nil
}
