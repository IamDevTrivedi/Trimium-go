package user

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
)

type user struct {
	ID        string
	FirstName string
	LastName  string
	Email     string
	Username  string
	CreatedAt int64
	UpdatedAt int64
}

// The MongoDB form of the record above. Only the repository works with this.
type userDocument struct {
	ID        bson.ObjectID `bson:"_id"`
	FirstName string        `bson:"first_name"`
	LastName  string        `bson:"last_name"`
	Email     string        `bson:"email"`
	Username  string        `bson:"username"`
	CreatedAt int64         `bson:"created_at"`
	UpdatedAt int64         `bson:"updated_at"`
}

type Repository interface {
	GetUserByID(ctx context.Context, id string) (*user, error)
	UsernameTakenBy(ctx context.Context, username, exceptUserID string) (bool, error)
	UpdateProfile(ctx context.Context, id, firstName, lastName, username string, updatedAt int64) error
}

type repository struct {
	redis *database.Redis
	mongo *database.Mongo
	s3    *database.S3
}

func NewRepository(redis *database.Redis, mongo *database.Mongo, s3 *database.S3) Repository {
	return &repository{redis: redis, mongo: mongo, s3: s3}
}

// GetUserByID returns a nil user when no account has the id.
func (r *repository) GetUserByID(ctx context.Context, id string) (*user, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("user: parse object id: %w", err)
	}

	var doc userDocument

	err = r.mongo.Collection(database.UsersCollection).FindOne(ctx, bson.M{"_id": objectID}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("user: get user by id: %w", err)
	}

	return &user{
		ID:        doc.ID.Hex(),
		FirstName: doc.FirstName,
		LastName:  doc.LastName,
		Email:     doc.Email,
		Username:  doc.Username,
		CreatedAt: doc.CreatedAt,
		UpdatedAt: doc.UpdatedAt,
	}, nil
}

// UsernameTakenBy reports whether an account other than exceptUserID has the username.
func (r *repository) UsernameTakenBy(ctx context.Context, username, exceptUserID string) (bool, error) {
	exceptObjectID, err := bson.ObjectIDFromHex(exceptUserID)
	if err != nil {
		return false, fmt.Errorf("user: parse object id: %w", err)
	}

	count, err := r.mongo.Collection(database.UsersCollection).CountDocuments(ctx, bson.M{"username": username, "_id": bson.M{"$ne": exceptObjectID}})
	if err != nil {
		return false, fmt.Errorf("user: check username: %w", err)
	}

	return count > 0, nil
}

// UpdateProfile returns ErrUsernameTaken when the unique index on username rejects the write.
func (r *repository) UpdateProfile(ctx context.Context, id, firstName, lastName, username string, updatedAt int64) error {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("user: parse object id: %w", err)
	}

	_, err = r.mongo.Collection(database.UsersCollection).UpdateOne(
		ctx,
		bson.M{"_id": objectID},
		bson.M{"$set": bson.M{
			"first_name": firstName,
			"last_name":  lastName,
			"username":   username,
			"updated_at": updatedAt,
		}},
	)
	if mongo.IsDuplicateKeyError(err) {
		return ErrUsernameTaken
	}
	if err != nil {
		return fmt.Errorf("user: update profile: %w", err)
	}

	return nil
}
