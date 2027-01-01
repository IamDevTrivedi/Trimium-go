package database

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type mongoIndex struct {
	collection string
	keys       bson.D
	unique     bool
}

// mongoIndexes lists every index the application needs, in creation order.
var mongoIndexes = []mongoIndex{
	{collection: UsersCollection, keys: bson.D{{Key: "email", Value: 1}}, unique: true},
	{collection: UsersCollection, keys: bson.D{{Key: "username", Value: 1}}, unique: true},
	{collection: MFACollection, keys: bson.D{{Key: "user_id", Value: 1}}, unique: true},
	{collection: SessionsCollection, keys: bson.D{{Key: "user_id", Value: 1}, {Key: "revoked_at", Value: 1}}},
	{collection: RefreshTokensCollection, keys: bson.D{{Key: "token_hash", Value: 1}}, unique: true},
	{collection: UploadsCollection, keys: bson.D{{Key: "user_id", Value: 1}, {Key: "status", Value: 1}}},
	{collection: WorkspaceMembersCollection, keys: bson.D{{Key: "workspace_id", Value: 1}, {Key: "user_id", Value: 1}}, unique: true},
	{collection: WorkspaceMembersCollection, keys: bson.D{{Key: "user_id", Value: 1}}},
	{collection: WorkspaceInvitationsCollection, keys: bson.D{{Key: "workspace_id", Value: 1}, {Key: "email", Value: 1}}, unique: true},
	{collection: WorkspaceInvitationsCollection, keys: bson.D{{Key: "email", Value: 1}, {Key: "status", Value: 1}}},
	{collection: WorkspaceEventsCollection, keys: bson.D{{Key: "workspace_id", Value: 1}, {Key: "created_at", Value: 1}}},
}

func ensureIndexes(ctx context.Context, db *mongo.Database) error {
	for _, idx := range mongoIndexes {
		model := mongo.IndexModel{
			Keys: idx.keys,
		}
		if idx.unique {
			model.Options = options.Index().SetUnique(true)
		}

		if _, err := db.Collection(idx.collection).Indexes().CreateOne(ctx, model); err != nil {
			return fmt.Errorf("%s %v: %w", idx.collection, idx.keys, err)
		}
	}

	return nil
}
