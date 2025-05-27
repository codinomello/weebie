package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/codinomello/weebie/internal/domain"
)

var ErrUserIDRequired = errors.New("user ID is required")

type userStore interface {
	FindByUID(context.Context, string) (*domain.User, error)
	Update(context.Context, string, *domain.User) (*domain.User, error)
	SoftDelete(context.Context, string) error
}

type UserService struct {
	users userStore
}

func NewUserService(users userStore) *UserService {
	return &UserService{users: users}
}

func (s *UserService) Get(ctx context.Context, uid string) (*domain.User, error) {
	if uid == "" {
		return nil, ErrUserIDRequired
	}
	user, err := s.users.FindByUID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (s *UserService) Update(ctx context.Context, uid string, data *domain.User) (*domain.User, error) {
	if uid == "" {
		return nil, ErrUserIDRequired
	}
	user, err := s.users.Update(ctx, uid, data)
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (s *UserService) Delete(ctx context.Context, uid string) error {
	if uid == "" {
		return ErrUserIDRequired
	}
	if err := s.users.SoftDelete(ctx, uid); err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	return nil
}
