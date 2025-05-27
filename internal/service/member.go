package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/codinomello/weebie/internal/domain"
)

var ErrInvalidMember = errors.New("project ID and user ID are required")

type memberCreator interface {
	Create(context.Context, *domain.Member) (*domain.Member, error)
}

type MemberService struct {
	members memberCreator
}

func NewMemberService(members memberCreator) *MemberService {
	return &MemberService{members: members}
}

func (s *MemberService) Create(ctx context.Context, member *domain.Member) (*domain.Member, error) {
	if member == nil || member.ProjectID.IsZero() || member.UserID.IsZero() {
		return nil, ErrInvalidMember
	}
	member.JoinedAt = time.Now()
	member.Status = "active"
	created, err := s.members.Create(ctx, member)
	if err != nil {
		return nil, fmt.Errorf("create member: %w", err)
	}
	return created, nil
}
