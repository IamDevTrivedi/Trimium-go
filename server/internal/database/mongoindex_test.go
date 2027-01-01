package database

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestMongoIndexes(t *testing.T) {
	want := []mongoIndex{
		{collection: "users", keys: bson.D{{Key: "email", Value: 1}}, unique: true},
		{collection: "users", keys: bson.D{{Key: "username", Value: 1}}, unique: true},
		{collection: "mfa", keys: bson.D{{Key: "user_id", Value: 1}}, unique: true},
		{collection: "sessions", keys: bson.D{{Key: "user_id", Value: 1}, {Key: "revoked_at", Value: 1}}},
		{collection: "refresh_tokens", keys: bson.D{{Key: "token_hash", Value: 1}}, unique: true},
		{collection: "uploads", keys: bson.D{{Key: "user_id", Value: 1}, {Key: "status", Value: 1}}},
		{collection: "workspaceMembers", keys: bson.D{{Key: "workspace_id", Value: 1}, {Key: "user_id", Value: 1}}, unique: true},
		{collection: "workspaceMembers", keys: bson.D{{Key: "user_id", Value: 1}}},
		{collection: "workspaceInvitations", keys: bson.D{{Key: "workspace_id", Value: 1}, {Key: "email", Value: 1}}, unique: true},
		{collection: "workspaceInvitations", keys: bson.D{{Key: "email", Value: 1}, {Key: "status", Value: 1}}},
		{collection: "workspaceEvents", keys: bson.D{{Key: "workspace_id", Value: 1}, {Key: "created_at", Value: 1}}},
	}

	if !reflect.DeepEqual(mongoIndexes, want) {
		t.Errorf("expected mongoIndexes %v, got %v", want, mongoIndexes)
	}
}

func TestEnsureIndexes_Unreachable(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping in -short mode: dials an unreachable local port")
	}

	client, err := mongo.Connect(options.Client().
		ApplyURI("mongodb://127.0.0.1:1/?serverSelectionTimeoutMS=100&connectTimeoutMS=100"))
	if err != nil {
		t.Fatalf("failed to build client: %v", err)
	}
	t.Cleanup(func() { _ = client.Disconnect(context.Background()) })

	err = ensureIndexes(t.Context(), client.Database("testdb"))
	if err == nil {
		t.Fatal("expected error for an unreachable server, got nil")
	}
	want := `users {"email":{"$numberInt":"1"}}: server selection error`
	if !strings.Contains(err.Error(), want) {
		t.Errorf("expected error containing %q, got %q", want, err.Error())
	}
}
