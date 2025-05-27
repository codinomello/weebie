package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/codinomello/weebie/internal/domain"
	"github.com/codinomello/weebie/internal/repository"
)

var (
	ErrInvalidToken = errors.New("invalid authentication token")
	ErrUserNotFound = errors.New("user not found")
)

type TokenVerifier interface {
	VerifyUID(ctx context.Context, idToken string) (string, error)
}

type ProfileService struct {
	userRepository repository.UserRepository
	tokenVerifier  TokenVerifier
}

func NewProfileService(
	userRepository repository.UserRepository,
	tokenVerifier TokenVerifier,
) *ProfileService {
	return &ProfileService{
		userRepository: userRepository,
		tokenVerifier:  tokenVerifier,
	}
}

func (s *ProfileService) GetProfile(
	ctx context.Context,
	idToken string,
) (*domain.User, error) {
	uid, err := s.tokenVerifier.VerifyUID(ctx, idToken)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	user, err := s.userRepository.FindByUID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve user profile: %w", err)
	}

	if user == nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}
