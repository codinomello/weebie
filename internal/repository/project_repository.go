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

var ErrProjectNotFound = errors.New("project not found")

type ProjectRepository interface {
	Create(ctx context.Context, p *domain.Project) (*domain.Project, error)
	FindByID(ctx context.Context, id primitive.ObjectID) (*domain.Project, error)
	FindByOwner(ctx context.Context, ownerID primitive.ObjectID) ([]domain.Project, error)
	FindByIDs(ctx context.Context, ids []primitive.ObjectID) ([]domain.Project, error)
	Update(ctx context.Context, id primitive.ObjectID, upd *domain.UpdateProjectRequest) (*mongo.UpdateResult, error)
	Delete(ctx context.Context, id primitive.ObjectID) (*mongo.DeleteResult, error)
	AddMember(ctx context.Context, projectID, userID primitive.ObjectID) error
	RemoveMember(ctx context.Context, projectID, userID primitive.ObjectID) error
}

type mongoProjectRepo struct {
	col *mongo.Collection
}

func NewProjectRepository(db *mongo.Database) ProjectRepository {
	return &mongoProjectRepo{col: db.Collection("projects")}
}

func (r *mongoProjectRepo) Create(ctx context.Context, p *domain.Project) (*domain.Project, error) {
	p.ID = primitive.NewObjectID()
	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now

	res, err := r.col.InsertOne(ctx, p)
	if err != nil {
		return nil, err
	}
	p.ID = res.InsertedID.(primitive.ObjectID)
	return p, nil
}

func (r *mongoProjectRepo) FindByID(ctx context.Context, id primitive.ObjectID) (*domain.Project, error) {
	var p domain.Project
	if err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&p); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.Join(ErrProjectNotFound, err)
		}
		return nil, err
	}
	return &p, nil
}

func (r *mongoProjectRepo) FindByOwner(ctx context.Context, ownerID primitive.ObjectID) ([]domain.Project, error) {
	cursor, err := r.col.Find(ctx, bson.M{"owner_uid": ownerID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var projects []domain.Project
	if err := cursor.All(ctx, &projects); err != nil {
		return nil, err
	}
	return projects, nil
}

func (r *mongoProjectRepo) Update(ctx context.Context, id primitive.ObjectID, upd *domain.UpdateProjectRequest) (*mongo.UpdateResult, error) {
	set := bson.M{"updated_at": time.Now()}
	if upd.Title != nil {
		set["title"] = *upd.Title
	}
	if upd.Year != nil {
		set["year"] = *upd.Year
	}
	if upd.Location != nil {
		set["location"] = *upd.Location
	}
	if upd.TargetAudience != nil {
		set["target_audience"] = *upd.TargetAudience
	}
	if upd.Details != nil {
		set["details"] = *upd.Details
	}
	if upd.Impact != nil {
		set["impact"] = *upd.Impact
	}
	if upd.Methodology != nil {
		set["methodology"] = *upd.Methodology
	}
	if upd.Icon != nil {
		set["icon"] = *upd.Icon
	}
	if upd.Status != nil {
		set["status"] = *upd.Status
	}
	if upd.Course != nil {
		set["course"] = *upd.Course
	}
	if upd.Area != nil {
		set["area"] = *upd.Area
	}
	if upd.Complexity != nil {
		set["complexity"] = *upd.Complexity
	}
	if upd.Budget != nil {
		set["budget"] = *upd.Budget
	}
	if upd.Materials != nil {
		set["materials"] = *upd.Materials
	}
	if upd.Partnerships != nil {
		set["partnerships"] = *upd.Partnerships
	}
	if upd.ODS != nil {
		set["ods"] = upd.ODS
	}
	return r.col.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": set})
}

func (r *mongoProjectRepo) Delete(ctx context.Context, id primitive.ObjectID) (*mongo.DeleteResult, error) {
	return r.col.DeleteOne(ctx, bson.M{"_id": id})
}

func (r *mongoProjectRepo) AddMember(ctx context.Context, projectID, userID primitive.ObjectID) error {
	_, err := r.col.UpdateOne(ctx, bson.M{"_id": projectID}, bson.M{"$addToSet": bson.M{"members": userID}})
	return err
}

func (r *mongoProjectRepo) RemoveMember(ctx context.Context, projectID, userID primitive.ObjectID) error {
	_, err := r.col.UpdateOne(ctx, bson.M{"_id": projectID}, bson.M{"$pull": bson.M{"members": userID}})
	return err
}

func (r *mongoProjectRepo) FindByIDs(ctx context.Context, ids []primitive.ObjectID) ([]domain.Project, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	cursor, err := r.col.Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var projects []domain.Project
	if err := cursor.All(ctx, &projects); err != nil {
		return nil, err
	}
	return projects, nil
}
