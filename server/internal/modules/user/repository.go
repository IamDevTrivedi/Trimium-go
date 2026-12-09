package user

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"server/internal/database"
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
}

type repository struct {
	mongo *database.Mongo
}

func NewRepository(mongo *database.Mongo) Repository {
	return &repository{mongo: mongo}
}

// GetUserByID returns a nil user when no account has the id.
func (r *repository) GetUserByID(ctx context.Context, id string) (*user, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("user: parse object id: %w", err)
	}

	var doc userDocument

	err = r.mongo.Collection(usersCollection).FindOne(ctx, bson.M{"_id": objectID}).Decode(&doc)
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
