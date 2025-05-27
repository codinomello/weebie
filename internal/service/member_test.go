package service

import (
	"context"
	"errors"
	"testing"

	"github.com/codinomello/weebie/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type fakeMemberCreator struct {
	called bool
}

func (f *fakeMemberCreator) Create(ctx context.Context, member *domain.Member) (*domain.Member, error) {
	f.called = true
	return member, nil
}

func TestMemberCreate(t *testing.T) {
	repo := &fakeMemberCreator{}
	svc := NewMemberService(repo)
	if _, err := svc.Create(context.Background(), &domain.Member{}); !errors.Is(err, ErrInvalidMember) {
		t.Fatalf("error = %v, want invalid member", err)
	}
	if repo.called {
		t.Fatal("repository called for invalid member")
	}
	member := &domain.Member{ProjectID: primitive.NewObjectID(), UserID: primitive.NewObjectID()}
	got, err := svc.Create(context.Background(), member)
	if err != nil || !repo.called || got.Status != "active" || got.JoinedAt.IsZero() {
		t.Fatalf("member = %v, error = %v", got, err)
	}
}
