package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/codinomello/weebie/internal/domain"
	"github.com/codinomello/weebie/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var ErrProjectNotFound = errors.New("project not found")
var ErrInvalidProject = errors.New("invalid project")
var ErrOwnerNotFound = errors.New("project owner not found")

type projectStore interface {
	FindByID(context.Context, primitive.ObjectID) (*domain.Project, error)
	FindByIDs(context.Context, []primitive.ObjectID) ([]domain.Project, error)
	FindByOwner(context.Context, primitive.ObjectID) ([]domain.Project, error)
	Create(context.Context, *domain.Project) (*domain.Project, error)
	Update(context.Context, primitive.ObjectID, *domain.UpdateProjectRequest) (*mongo.UpdateResult, error)
	Delete(context.Context, primitive.ObjectID) (*mongo.DeleteResult, error)
}

type memberStore interface {
	FindByProject(context.Context, primitive.ObjectID) ([]domain.Member, error)
	FindByUser(context.Context, primitive.ObjectID) ([]domain.Member, error)
	Create(context.Context, *domain.Member) (*domain.Member, error)
	DeleteByProject(context.Context, primitive.ObjectID) (*mongo.DeleteResult, error)
}

type userLookup interface {
	FindByUID(context.Context, string) (*domain.User, error)
}

type ProjectService struct {
	projects projectStore
	members  memberStore
	users    userLookup
}

func NewProjectService(projects projectStore, members memberStore, users userLookup) *ProjectService {
	return &ProjectService{projects: projects, members: members, users: users}
}

func (s *ProjectService) FindByID(ctx context.Context, id primitive.ObjectID) (*domain.Project, error) {
	project, err := s.projects.FindByID(ctx, id)
	if errors.Is(err, repository.ErrProjectNotFound) {
		return nil, ErrProjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find project: %w", err)
	}
	return project, nil
}

func (s *ProjectService) Update(ctx context.Context, id primitive.ObjectID, updates *domain.UpdateProjectRequest) (*domain.Project, error) {
	if _, err := s.FindByID(ctx, id); err != nil {
		return nil, err
	}
	updates.UpdatedAt = time.Now()
	result, err := s.projects.Update(ctx, id, updates)
	if err != nil {
		return nil, fmt.Errorf("update project: %w", err)
	}
	if result.MatchedCount == 0 {
		return nil, ErrProjectNotFound
	}
	if result.ModifiedCount == 0 {
		return nil, errors.New("no project data was modified")
	}
	return s.FindByID(ctx, id)
}

func (s *ProjectService) Delete(ctx context.Context, id primitive.ObjectID) error {
	if _, err := s.FindByID(ctx, id); err != nil {
		return err
	}
	if _, err := s.members.DeleteByProject(ctx, id); err != nil {
		return fmt.Errorf("delete project members: %w", err)
	}
	result, err := s.projects.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("delete project: %w", err)
	}
	if result.DeletedCount == 0 {
		return ErrProjectNotFound
	}
	return nil
}
