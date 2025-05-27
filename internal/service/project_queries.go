package service

import (
	"context"
	"fmt"

	"github.com/codinomello/weebie/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (s *ProjectService) Members(ctx context.Context, id primitive.ObjectID) ([]domain.Member, error) {
	if _, err := s.FindByID(ctx, id); err != nil {
		return nil, err
	}
	members, err := s.members.FindByProject(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find project members: %w", err)
	}
	return members, nil
}

func (s *ProjectService) ForUser(ctx context.Context, uid string) ([]domain.Project, error) {
	user, err := s.users.FindByUID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	owned, err := s.projects.FindByOwner(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("find owned projects: %w", err)
	}
	memberships, err := s.members.FindByUser(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("find memberships: %w", err)
	}
	ids := make([]primitive.ObjectID, 0, len(memberships))
	for _, member := range memberships {
		ids = append(ids, member.ProjectID)
	}
	joined, err := s.projects.FindByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("find joined projects: %w", err)
	}
	all := make(map[primitive.ObjectID]domain.Project)
	for _, project := range owned {
		all[project.ID] = project
	}
	for _, project := range joined {
		all[project.ID] = project
	}
	var result []domain.Project
	for _, project := range all {
		result = append(result, project)
	}
	return result, nil
}
