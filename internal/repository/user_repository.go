package repository

import (
	"context"
	"errors"
	"time"

	"github.com/codinomello/weebie/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var ErrUserExists = errors.New("user already exists")

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) (*domain.User, error)
	FindByUID(ctx context.Context, uid string) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, uid string, data *domain.User) (*domain.User, error)
	SoftDelete(ctx context.Context, uid string) error
}

type mongoUserRepo struct {
	col *mongo.Collection
}

func NewUserRepository(db *mongo.Database) UserRepository {
	return &mongoUserRepo{col: db.Collection("users")}
}

func (r *mongoUserRepo) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	user.ID = primitive.NewObjectID()
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now
	if user.Status == "" {
		user.Status = "active"
	}

	if _, err := r.col.InsertOne(ctx, user); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, ErrUserExists
		}
		return nil, err
	}
	return user, nil
}

func (r *mongoUserRepo) FindByUID(ctx context.Context, uid string) (*domain.User, error) {
	var u domain.User
	filter := bson.M{"uid": uid, "$or": []bson.M{{"deleted_at": nil}, {"deleted_at": bson.M{"$exists": false}}}}
	if err := r.col.FindOne(ctx, filter).Decode(&u); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *mongoUserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User
	filter := bson.M{"email": email, "$or": []bson.M{{"deleted_at": nil}, {"deleted_at": bson.M{"$exists": false}}}}
	if err := r.col.FindOne(ctx, filter).Decode(&u); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *mongoUserRepo) Update(ctx context.Context, uid string, data *domain.User) (*domain.User, error) {
	set := bson.M{"updated_at": time.Now()}
	if data.Name != "" {
		set["name"] = data.Name
	}
	if data.Email != "" {
		set["email"] = data.Email
	}
	if data.Phone != "" {
		set["phone"] = data.Phone
	}

	filter := bson.M{"uid": uid}
	if _, err := r.col.UpdateOne(ctx, filter, bson.M{"$set": set}); err != nil {
		return nil, err
	}
	return r.FindByUID(ctx, uid)
}

func (r *mongoUserRepo) SoftDelete(ctx context.Context, uid string) error {
	now := time.Now()
	_, err := r.col.UpdateOne(ctx, bson.M{"uid": uid}, bson.M{"$set": bson.M{
		"deleted_at": now,
		"status":     "deleted",
		"updated_at": now,
	}})
	return err
}
