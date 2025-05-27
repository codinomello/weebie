package controller

import (
	"context"

	"github.com/codinomello/weebie/internal/domain"
	"github.com/codinomello/weebie/internal/repository"
	"github.com/codinomello/weebie/internal/service"
)

type MemberController struct {
	members *service.MemberService
}

func NewMemberController(members repository.MemberRepository) *MemberController {
	return &MemberController{members: service.NewMemberService(members)}
}

func (c *MemberController) CreateMember(ctx context.Context, member *domain.Member) (*domain.Member, error) {
	return c.members.Create(ctx, member)
}
