package service

import (
	"context"
	"errors"
	"testing"

	"github.com/codinomello/weebie/internal/domain"
)

type fakeUserStore struct {
	user    *domain.User
	deleted string
}

func (f *fakeUserStore) FindByUID(ctx context.Context, uid string) (*domain.User, error) {
	return f.user, nil
}
func (f *fakeUserStore) Update(ctx context.Context, uid string, data *domain.User) (*domain.User, error) {
	return f.user, nil
}
func (f *fakeUserStore) SoftDelete(ctx context.Context, uid string) error {
	f.deleted = uid
	return nil
}

func TestUserService(t *testing.T) {
	store := &fakeUserStore{user: &domain.User{UID: "test"}}
	svc := NewUserService(store)
	got, err := svc.Get(context.Background(), "test")
	if err != nil || got != store.user {
		t.Fatalf("user = %v, error = %v", got, err)
	}
	store.user = nil
	if _, err := svc.Get(context.Background(), "missing"); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("error = %v", err)
	}
	if err := svc.Delete(context.Background(), "test"); err != nil || store.deleted != "test" {
		t.Fatalf("deleted = %q, error = %v", store.deleted, err)
	}
}
