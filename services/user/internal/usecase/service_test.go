package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/fedlify/fedlify-backend/internal/pkg/pagination"
	"github.com/fedlify/fedlify-backend/services/user/internal/adapter"
	"github.com/fedlify/fedlify-backend/services/user/internal/domain"
)

func makeUser(id string, created time.Time) domain.User {
	return domain.User{ID: id, Email: id + "@example.com", CreatedAt: created}
}

func TestUpdateProfileMutatesName(t *testing.T) {
	repo := adapter.NewMemoryRepository()
	svc := New(repo)
	ctx := context.Background()
	user := makeUser("id1", time.Now())
	if err := repo.Save(ctx, user); err != nil {
		t.Fatalf("save: %v", err)
	}
	updated, err := svc.UpdateProfile(ctx, user.ID, "New", "")
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Name != "New" {
		t.Fatalf("name not updated")
	}
}

func TestListRespectsPagination(t *testing.T) {
	repo := adapter.NewMemoryRepository()
	svc := New(repo)
	ctx := context.Background()
	for i := 0; i < 25; i++ {
		user := makeUser(time.Now().Add(time.Duration(i)*time.Second).Format("20060102150405"), time.Now().Add(time.Duration(i)*time.Second))
		if err := repo.Save(ctx, user); err != nil {
			t.Fatalf("save: %v", err)
		}
	}
	page, err := svc.List(ctx, pagination.Params{Page: 2, PageSize: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(page) != 10 {
		t.Fatalf("expected 10 got %d", len(page))
	}
}

func TestEnsureRepository(t *testing.T) {
	if err := EnsureRepository(nil); err == nil {
		t.Fatal("expected error")
	}
	repo := adapter.NewMemoryRepository()
	if err := EnsureRepository(repo); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
