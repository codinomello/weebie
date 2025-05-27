package repository

import (
	"context"
	"errors"
	"time"

	"github.com/codinomello/weebie/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MemberRepository interface {
	Create(ctx context.Context, m *domain.Member) (*domain.Member, error)
	FindByProject(ctx context.Context, projectID primitive.ObjectID) ([]domain.Member, error)
	FindByUser(ctx context.Context, userID primitive.ObjectID) ([]domain.Member, error)
	Exists(ctx context.Context, projectID, userID primitive.ObjectID) (bool, error)
	DeleteByProject(ctx context.Context, projectID primitive.ObjectID) (*mongo.DeleteResult, error)
	DeleteByProjectAndUser(ctx context.Context, projectID, userID primitive.ObjectID) (*mongo.DeleteResult, error)
}

type mongoMemberRepo struct {
	col *mongo.Collection
}

func NewMemberRepository(db *mongo.Database) MemberRepository {
	return &mongoMemberRepo{col: db.Collection("members")}
}

func (r *mongoMemberRepo) Create(ctx context.Context, m *domain.Member) (*domain.Member, error) {
	m.ID = primitive.NewObjectID()
	now := time.Now()
	m.JoinedAt = now
	m.CreatedAt = now
	m.UpdatedAt = now
	if m.Status == "" {
		m.Status = "active"
	}
	res, err := r.col.InsertOne(ctx, m)
	if err != nil {
		return nil, err
	}
	m.ID = res.InsertedID.(primitive.ObjectID)
	return m, nil
}

func (r *mongoMemberRepo) FindByProject(ctx context.Context, projectID primitive.ObjectID) ([]domain.Member, error) {
	cursor, err := r.col.Find(ctx, bson.M{"project_id": projectID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var members []domain.Member
	if err := cursor.All(ctx, &members); err != nil {
		return nil, err
	}
	return members, nil
}

func (r *mongoMemberRepo) Exists(ctx context.Context, projectID, userID primitive.ObjectID) (bool, error) {
	err := r.col.FindOne(ctx, bson.M{"project_id": projectID, "user_id": userID},
		options.FindOne().SetProjection(bson.M{"_id": 1})).Err()
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *mongoMemberRepo) DeleteByProject(ctx context.Context, projectID primitive.ObjectID) (*mongo.DeleteResult, error) {
	return r.col.DeleteMany(ctx, bson.M{"project_id": projectID})
}

func (r *mongoMemberRepo) DeleteByProjectAndUser(ctx context.Context, projectID, userID primitive.ObjectID) (*mongo.DeleteResult, error) {
	return r.col.DeleteOne(ctx, bson.M{"project_id": projectID, "user_id": userID})
}

func (r *mongoMemberRepo) FindByUser(ctx context.Context, userID primitive.ObjectID) ([]domain.Member, error) {
	cursor, err := r.col.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var members []domain.Member
	if err := cursor.All(ctx, &members); err != nil {
		return nil, err
	}
	return members, nil
}
