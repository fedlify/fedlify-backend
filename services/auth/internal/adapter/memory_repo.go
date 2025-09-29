package adapter

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/fedlify/fedlify-backend/services/auth/internal/domain"
)

// MemoryRepository is an in-memory implementation useful for tests and bootstrap.
type MemoryRepository struct {
	mu            sync.RWMutex
	users         map[string]domain.User
	refreshTokens map[string]map[string]time.Time
}

// NewMemoryRepository constructs a new repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		users:         map[string]domain.User{},
		refreshTokens: map[string]map[string]time.Time{},
	}
}

// GetOrCreateUser saves the user if not present and returns it.
func (r *MemoryRepository) GetOrCreateUser(_ context.Context, user domain.User) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.users[user.ID]; ok {
		return existing, nil
	}
	r.users[user.ID] = user
	return user, nil
}

// StoreRefreshToken stores a refresh token expiry for a user.
func (r *MemoryRepository) StoreRefreshToken(_ context.Context, userID, token string, expiresAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.refreshTokens[userID]; !ok {
		r.refreshTokens[userID] = map[string]time.Time{}
	}
	r.refreshTokens[userID][token] = expiresAt
	return nil
}

// ValidateRefreshToken ensures a refresh token exists and is not expired.
func (r *MemoryRepository) ValidateRefreshToken(_ context.Context, userID, token string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tokens, ok := r.refreshTokens[userID]
	if !ok {
		return fmt.Errorf("refresh token missing")
	}
	exp, ok := tokens[token]
	if !ok {
		return fmt.Errorf("refresh token missing")
	}
	if time.Now().After(exp) {
		return fmt.Errorf("refresh token expired")
	}
	return nil
}

// RevokeRefreshToken deletes the refresh token.
func (r *MemoryRepository) RevokeRefreshToken(_ context.Context, userID, token string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if tokens, ok := r.refreshTokens[userID]; ok {
		delete(tokens, token)
	}
	return nil
}
