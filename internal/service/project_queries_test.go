package service

import (
	"context"
	"testing"

	"github.com/codinomello/weebie/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type queryProjects struct {
	projectStore
	owned  []domain.Project
	joined []domain.Project
}

func (f queryProjects) FindByOwner(context.Context, primitive.ObjectID) ([]domain.Project, error) {
	return f.owned, nil
}
func (f queryProjects) FindByIDs(context.Context, []primitive.ObjectID) ([]domain.Project, error) {
	return f.joined, nil
}

type queryMembers struct {
	memberStore
	members []domain.Member
}

func (f queryMembers) FindByUser(context.Context, primitive.ObjectID) ([]domain.Member, error) {
	return f.members, nil
}

func TestProjectsForUserDeduplicates(t *testing.T) {
	id := primitive.NewObjectID()
	project := domain.Project{ID: id}
	projects := queryProjects{owned: []domain.Project{project}, joined: []domain.Project{project}}
	members := queryMembers{members: []domain.Member{{ProjectID: id}}}
	users := &fakeUserStore{user: &domain.User{ID: primitive.NewObjectID()}}
	got, err := NewProjectService(projects, members, users).ForUser(context.Background(), "user")
	if err != nil || len(got) != 1 || got[0].ID != id {
		t.Fatalf("projects = %v, error = %v", got, err)
	}
}
