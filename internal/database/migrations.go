package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func Migrate(ctx context.Context, db *mongo.Database) error {
	idxCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	userIndexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "uid", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "cpf", Value: 1}}, Options: options.Index().SetUnique(true).SetSparse(true)},
		{Keys: bson.D{{Key: "status", Value: 1}}},
		{Keys: bson.D{{Key: "created_at", Value: -1}}},
	}

	projectIndexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "owner_uid", Value: 1}}},
		{Keys: bson.D{{Key: "title", Value: "text"}, {Key: "details", Value: "text"}}},
		{Keys: bson.D{{Key: "year", Value: -1}}},
		{Keys: bson.D{{Key: "ods", Value: 1}}},
		{Keys: bson.D{{Key: "created_at", Value: -1}}},
	}

	memberIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "user_id", Value: 1}, {Key: "project_id", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{Keys: bson.D{{Key: "project_id", Value: 1}}},
		{Keys: bson.D{{Key: "status", Value: 1}}},
	}

	for _, pair := range []struct {
		col     string
		indexes []mongo.IndexModel
	}{
		{"users", userIndexes},
		{"projects", projectIndexes},
		{"members", memberIndexes},
	} {
		if _, err := db.Collection(pair.col).Indexes().CreateMany(idxCtx, pair.indexes); err != nil {
			return fmt.Errorf("failed to create indexes on %s: %w", pair.col, err)
		}
	}

	log.Println("indexes created successfully")
	return nil
}
