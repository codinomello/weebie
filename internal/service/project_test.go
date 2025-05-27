package service

import (
	"context"
	"errors"
	"testing"

	"github.com/codinomello/weebie/internal/domain"
	"github.com/codinomello/weebie/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type fakeProjectFinder struct {
	repository.ProjectRepository
	project *domain.Project
	err     error
}

func (f fakeProjectFinder) FindByID(ctx context.Context, id primitive.ObjectID) (*domain.Project, error) {
	return f.project, f.err
}

func TestProjectFindByID(t *testing.T) {
	id := primitive.NewObjectID()
	want := &domain.Project{ID: id}
	got, err := NewProjectService(fakeProjectFinder{project: want}, nil, nil).FindByID(context.Background(), id)
	if err != nil || got != want {
		t.Fatalf("project = %v, error = %v", got, err)
	}
	_, err = NewProjectService(fakeProjectFinder{err: repository.ErrProjectNotFound}, nil, nil).FindByID(context.Background(), id)
	if !errors.Is(err, ErrProjectNotFound) {
		t.Fatalf("error = %v, want project not found", err)
	}
}
