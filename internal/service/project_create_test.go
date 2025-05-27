package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/codinomello/weebie/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type createProjectStore struct {
	projectStore
	deleted bool
}

func (f *createProjectStore) Create(ctx context.Context, project *domain.Project) (*domain.Project, error) {
	project.ID = primitive.NewObjectID()
	return project, nil
}

func (f *createProjectStore) Delete(ctx context.Context, id primitive.ObjectID) (*mongo.DeleteResult, error) {
	f.deleted = true
	return &mongo.DeleteResult{DeletedCount: 1}, nil
}

type failingMemberStore struct{ memberStore }

func (f failingMemberStore) Create(ctx context.Context, member *domain.Member) (*domain.Member, error) {
	return nil, errors.New("member write failed")
}

func TestProjectCreateRollsBackOnMemberFailure(t *testing.T) {
	projects := &createProjectStore{}
	users := &fakeUserStore{user: &domain.User{ID: primitive.NewObjectID()}}
	svc := NewProjectService(projects, failingMemberStore{}, users)
	req := &domain.CreateProjectRequest{
		Title: "Project", Year: time.Now().Year(), Location: "City", TargetAudience: "Community",
		Details: "Details", Impact: "Impact", Methodology: "Method", Course: "Course", Area: "Area",
		Complexity: "Medium", TermsAccepted: true,
	}
	if _, err := svc.Create(context.Background(), req, "owner"); err == nil {
		t.Fatal("expected member error")
	}
	if !projects.deleted {
		t.Fatal("expected project rollback")
	}
}
