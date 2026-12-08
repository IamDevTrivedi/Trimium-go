package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"server/internal/database"
)

type user struct {
	FirstName    string `bson:"first_name"`
	LastName     string `bson:"last_name"`
	Email        string `bson:"email"`
	Username     string `bson:"username"`
	PasswordHash string `bson:"password_hash"`
	CreatedAt    int64  `bson:"created_at"`
	UpdatedAt    int64  `bson:"updated_at"`
}

type signUpCID struct {
	Email string `json:"email"`
	IP    string `json:"IP"`
	UA    string `json:"UA"`
}

type resetRID struct {
	Email string `json:"email"`
	IP    string `json:"IP"`
	UA    string `json:"UA"`
}

type Repository interface {
	GetUserByEmail(ctx context.Context, email string) (*user, error)
	StoreSignUpCID(ctx context.Context, cid string, record signUpCID, ttl time.Duration) error
	GetSignUpCID(ctx context.Context, cid string) (*signUpCID, error)
	MarkSignUpCIDVerified(ctx context.Context, cid string, record signUpCID, ttl time.Duration) error
	GetVerifiedSignUpCID(ctx context.Context, cid string) (*signUpCID, error)
	DeleteVerifiedSignUpCID(ctx context.Context, cid string) error
	UsernameExists(ctx context.Context, username string) (bool, error)
	CreateUser(ctx context.Context, u user) error
	UpdateUserPassword(ctx context.Context, email, passwordHash string, updatedAt int64) error
	StoreResetRID(ctx context.Context, rid string, record resetRID, ttl time.Duration) error
	GetResetRID(ctx context.Context, rid string) (*resetRID, error)
	MarkResetRIDVerified(ctx context.Context, rid string, record resetRID, ttl time.Duration) error
	GetVerifiedResetRID(ctx context.Context, rid string) (*resetRID, error)
	DeleteVerifiedResetRID(ctx context.Context, rid string) error
	SetPasswordResetEmailCooldown(ctx context.Context, email string, ttl time.Duration) (bool, error)
}

type repository struct {
	redis *database.Redis
	mongo *database.Mongo
}

func NewRepository(redis *database.Redis, mongo *database.Mongo) Repository {
	return &repository{redis: redis, mongo: mongo}
}

// GetUserByEmail returns a nil user when no account uses the email address.
func (r *repository) GetUserByEmail(ctx context.Context, email string) (*user, error) {
	var u user

	err := r.mongo.Collection(usersCollection).FindOne(ctx, bson.M{"email": email}).Decode(&u)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: get user by email: %w", err)
	}

	return &u, nil
}

func (r *repository) UsernameExists(ctx context.Context, username string) (bool, error) {
	count, err := r.mongo.Collection(usersCollection).CountDocuments(ctx, bson.M{"username": username})
	if err != nil {
		return false, fmt.Errorf("auth: check username existence: %w", err)
	}

	return count > 0, nil
}

func (r *repository) CreateUser(ctx context.Context, u user) error {
	if _, err := r.mongo.Collection(usersCollection).InsertOne(ctx, u); err != nil {
		return fmt.Errorf("auth: create user: %w", err)
	}

	return nil
}

// UpdateUserPassword returns ErrUserNotFound when no account uses the email address.
func (r *repository) UpdateUserPassword(ctx context.Context, email, passwordHash string, updatedAt int64) error {
	result, err := r.mongo.Collection(usersCollection).UpdateOne(
		ctx,
		bson.M{"email": email},
		bson.M{"$set": bson.M{"password_hash": passwordHash, "updated_at": updatedAt}},
	)
	if err != nil {
		return fmt.Errorf("auth: update user password: %w", err)
	}
	if result.MatchedCount == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *repository) StoreSignUpCID(ctx context.Context, cid string, record signUpCID, ttl time.Duration) error {
	payload, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("auth: marshal signup cid: %w", err)
	}

	key := nonVerifiedCIDKeyPrefix + cid
	if err := r.redis.Client().Set(ctx, key, payload, ttl).Err(); err != nil {
		return fmt.Errorf("auth: store signup cid: %w", err)
	}

	return nil
}

// GetSignUpCID returns a nil record when the cid is unknown or has expired.
func (r *repository) GetSignUpCID(ctx context.Context, cid string) (*signUpCID, error) {
	key := nonVerifiedCIDKeyPrefix + cid

	payload, err := r.redis.Client().Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: get signup cid: %w", err)
	}

	var record signUpCID
	if err := json.Unmarshal(payload, &record); err != nil {
		return nil, fmt.Errorf("auth: unmarshal signup cid: %w", err)
	}

	return &record, nil
}

// MarkSignUpCIDVerified moves the record from the non-verified prefix to the verified one in a single transaction.
func (r *repository) MarkSignUpCIDVerified(ctx context.Context, cid string, record signUpCID, ttl time.Duration) error {
	payload, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("auth: marshal signup cid: %w", err)
	}

	pipe := r.redis.Client().TxPipeline()
	pipe.Del(ctx, nonVerifiedCIDKeyPrefix+cid)
	pipe.Set(ctx, verifiedCIDKeyPrefix+cid, payload, ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("auth: mark signup cid verified: %w", err)
	}

	return nil
}

// GetVerifiedSignUpCID returns a nil record when the cid is unknown or has expired.
func (r *repository) GetVerifiedSignUpCID(ctx context.Context, cid string) (*signUpCID, error) {
	key := verifiedCIDKeyPrefix + cid

	payload, err := r.redis.Client().Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: get verified signup cid: %w", err)
	}

	var record signUpCID
	if err := json.Unmarshal(payload, &record); err != nil {
		return nil, fmt.Errorf("auth: unmarshal verified signup cid: %w", err)
	}

	return &record, nil
}

func (r *repository) DeleteVerifiedSignUpCID(ctx context.Context, cid string) error {
	key := verifiedCIDKeyPrefix + cid
	if err := r.redis.Client().Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("auth: delete verified signup cid: %w", err)
	}

	return nil
}

func (r *repository) StoreResetRID(ctx context.Context, rid string, record resetRID, ttl time.Duration) error {
	payload, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("auth: marshal reset rid: %w", err)
	}

	key := nonVerifiedRIDKeyPrefix + rid
	if err := r.redis.Client().Set(ctx, key, payload, ttl).Err(); err != nil {
		return fmt.Errorf("auth: store reset rid: %w", err)
	}

	return nil
}

// GetResetRID returns a nil record when the rid is unknown or has expired.
func (r *repository) GetResetRID(ctx context.Context, rid string) (*resetRID, error) {
	key := nonVerifiedRIDKeyPrefix + rid

	payload, err := r.redis.Client().Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: get reset rid: %w", err)
	}

	var record resetRID
	if err := json.Unmarshal(payload, &record); err != nil {
		return nil, fmt.Errorf("auth: unmarshal reset rid: %w", err)
	}

	return &record, nil
}

// MarkResetRIDVerified moves the record from the non-verified prefix to the verified one in a single transaction.
func (r *repository) MarkResetRIDVerified(ctx context.Context, rid string, record resetRID, ttl time.Duration) error {
	payload, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("auth: marshal reset rid: %w", err)
	}

	pipe := r.redis.Client().TxPipeline()
	pipe.Del(ctx, nonVerifiedRIDKeyPrefix+rid)
	pipe.Set(ctx, verifiedRIDKeyPrefix+rid, payload, ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("auth: mark reset rid verified: %w", err)
	}

	return nil
}

// GetVerifiedResetRID returns a nil record when the rid is unknown or has expired.
func (r *repository) GetVerifiedResetRID(ctx context.Context, rid string) (*resetRID, error) {
	key := verifiedRIDKeyPrefix + rid

	payload, err := r.redis.Client().Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: get verified reset rid: %w", err)
	}

	var record resetRID
	if err := json.Unmarshal(payload, &record); err != nil {
		return nil, fmt.Errorf("auth: unmarshal verified reset rid: %w", err)
	}

	return &record, nil
}

func (r *repository) DeleteVerifiedResetRID(ctx context.Context, rid string) error {
	key := verifiedRIDKeyPrefix + rid
	if err := r.redis.Client().Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("auth: delete verified reset rid: %w", err)
	}

	return nil
}

// SetPasswordResetEmailCooldown reports whether a reset email may be sent now; false means one was already sent within the cooldown.
func (r *repository) SetPasswordResetEmailCooldown(ctx context.Context, email string, ttl time.Duration) (bool, error) {
	key := passwordResetEmailCooldownKeyPrefix + email
	allowed, err := r.redis.Client().SetNX(ctx, key, 1, ttl).Result()
	if err != nil {
		return false, fmt.Errorf("auth: set password reset email cooldown: %w", err)
	}

	return allowed, nil
}
