package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// ensureFallbackProfilePhotoUpload inserts the uploads document of the fallback profile photo when it is missing.
func ensureFallbackProfilePhotoUpload(ctx context.Context, db *mongo.Database) error {
	now := time.Now().UnixMilli()

	_, err := db.Collection(UploadsCollection).InsertOne(ctx, bson.M{
		"_id":          FallbackProfilePhotoObjectName,
		"content_type": fallbackProfilePhotoContentType,
		"status":       "processed",
		"created_at":   now,
		"updated_at":   now,
	})
	if err != nil && !mongo.IsDuplicateKeyError(err) {
		return fmt.Errorf("insert %q: %w", FallbackProfilePhotoObjectName, err)
	}

	return nil
}
