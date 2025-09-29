package adapter

import (
	"context"
	"errors"
	"sync"

	"github.com/fedlify/fedlify-backend/services/user/internal/domain"
)

// MemoryRepository stores users in memory for bootstrap/testing workflows.
type MemoryRepository struct {
	mu   sync.RWMutex
	data map[string]domain.User
}

// NewMemoryRepository constructs a new repo.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{data: map[string]domain.User{}}
}

// Save stores a user.
func (r *MemoryRepository) Save(_ context.Context, user domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[user.ID] = user
	return nil
}

// Get fetches a user by id.
func (r *MemoryRepository) Get(_ context.Context, id string) (domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	user, ok := r.data[id]
	if !ok {
		return domain.User{}, errors.New("user not found")
	}
	return user, nil
}

// List returns all users.
func (r *MemoryRepository) List(_ context.Context) ([]domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.User, 0, len(r.data))
	for _, user := range r.data {
		out = append(out, user)
	}
	return out, nil
}
