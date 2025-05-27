package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/codinomello/weebie/internal/domain"
)

func (s *ProjectService) Create(ctx context.Context, req *domain.CreateProjectRequest, ownerUID string) (*domain.Project, error) {
	if ownerUID == "" {
		return nil, errors.New("owner UID is required")
	}
	if req == nil {
		return nil, errors.New("project request is required")
	}
	if err := ValidateProjectRequest(req); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidProject, err)
	}
	owner, err := s.users.FindByUID(ctx, ownerUID)
	if err != nil {
		return nil, fmt.Errorf("find project owner: %w", err)
	}
	if owner == nil {
		return nil, ErrOwnerNotFound
	}
	now := time.Now()
	project := &domain.Project{
		OwnerUID: owner.ID,
		Title:    req.Title, Year: req.Year, Location: req.Location, TargetAudience: req.TargetAudience,
		Details: req.Details, Impact: req.Impact, Methodology: req.Methodology, Icon: req.Icon, Status: req.Status,
		Course: req.Course, Area: req.Area, Complexity: req.Complexity, ODS: req.ODS,
		Budget: req.Budget, Materials: req.Materials, Partnerships: req.Partnerships,
		TermsAccepted: req.TermsAccepted, PublicData: req.PublicData, CreatedAt: now, UpdatedAt: now,
	}
	if project.Status == "" {
		project.Status = "active"
	}
	created, err := s.projects.Create(ctx, project)
	if err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}
	member := &domain.Member{
		ProjectID: created.ID, UserID: owner.ID, Role: "owner", Status: "active",
		JoinedAt: now, CreatedAt: now, UpdatedAt: now,
	}
	if _, err := s.members.Create(ctx, member); err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_, cleanupErr := s.projects.Delete(cleanupCtx, created.ID)
		if cleanupErr != nil {
			return nil, errors.Join(fmt.Errorf("create owner membership: %w", err), fmt.Errorf("remove incomplete project: %w", cleanupErr))
		}
		return nil, fmt.Errorf("create owner membership: %w", err)
	}
	return created, nil
}
