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
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
)

type user struct {
	ID             string
	FirstName      string
	LastName       string
	Email          string
	Username       string
	ProfilePhotoID string
	PasswordHash   string
	CreatedAt      int64
	UpdatedAt      int64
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

type mfa struct {
	DeviceName      string
	EncryptedSecret string
	CreatedAt       int64
	VerifiedAt      int64
}

type session struct {
	ID            string
	UserID        string
	UserAgent     string
	IP            string
	Geolocation   string
	AbsExpiry     int64
	CreatedAt     int64
	LastActiveAt  int64
	RevokedAt     *int64
	RevokedReason *string
}

type refreshToken struct {
	ID        string
	SessionID string
	TokenHash string
	CreatedAt int64
	ExpiresAt int64
	UsedAt    *int64
}

// The MongoDB form of the records above. Only the repository works with these.
type userDocument struct {
	ID             bson.ObjectID `bson:"_id"`
	FirstName      string        `bson:"first_name"`
	LastName       string        `bson:"last_name"`
	Email          string        `bson:"email"`
	Username       string        `bson:"username"`
	ProfilePhotoID string        `bson:"profile_photo_id"`
	PasswordHash   string        `bson:"password_hash"`
	CreatedAt      int64         `bson:"created_at"`
	UpdatedAt      int64         `bson:"updated_at"`
}

type mfaDocument struct {
	ID              bson.ObjectID `bson:"_id"`
	UserID          bson.ObjectID `bson:"user_id"`
	DeviceName      string        `bson:"device_name"`
	EncryptedSecret string        `bson:"encrypted_secret"`
	CreatedAt       int64         `bson:"created_at"`
	VerifiedAt      *int64        `bson:"verified_at"`
}

type sessionDocument struct {
	ID            bson.ObjectID `bson:"_id"`
	UserID        bson.ObjectID `bson:"user_id"`
	UserAgent     string        `bson:"useragent"`
	IP            string        `bson:"ip"`
	Geolocation   string        `bson:"geolocation"`
	AbsExpiry     int64         `bson:"abs_expiry"`
	CreatedAt     int64         `bson:"created_at"`
	LastActiveAt  int64         `bson:"last_active_at"`
	RevokedAt     *int64        `bson:"revoked_at"`
	RevokedReason *string       `bson:"revoked_reason"`
}

type refreshTokenDocument struct {
	ID         bson.ObjectID  `bson:"_id"`
	SessionID  bson.ObjectID  `bson:"session_id"`
	TokenHash  string         `bson:"token_hash"`
	CreatedAt  int64          `bson:"created_at"`
	ExpiresAt  int64          `bson:"expires_at"`
	UsedAt     *int64         `bson:"used_at"`
	ReplacedBy *bson.ObjectID `bson:"replaced_by"`
}

type Repository interface {
	GetUserByEmail(ctx context.Context, email string) (*user, error)
	GetUserByID(ctx context.Context, id string) (*user, error)
	StoreSignUpCID(ctx context.Context, cid string, record signUpCID, ttl time.Duration) error
	GetSignUpCID(ctx context.Context, cid string) (*signUpCID, error)
	MarkSignUpCIDVerified(ctx context.Context, cid string, record signUpCID, ttl time.Duration) error
	GetVerifiedSignUpCID(ctx context.Context, cid string) (*signUpCID, error)
	DeleteVerifiedSignUpCID(ctx context.Context, cid string) error
	UsernameExists(ctx context.Context, username string) (bool, error)
	CreateUser(ctx context.Context, u user) error
	GetMFAByUserID(ctx context.Context, userID string) (*mfa, error)
	StoreMFADevice(ctx context.Context, userID string, device mfa) error
	MarkMFAVerified(ctx context.Context, userID string, verifiedAt int64, recoveryCodeHashes []string) (bool, error)
	DeleteMFA(ctx context.Context, userID string) (bool, error)
	DeleteMFAByRecoveryCode(ctx context.Context, userID, recoveryCodeHash string) (bool, error)
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*refreshToken, error)
	GetSessionByID(ctx context.Context, sessionID string) (*session, error)
	NewSessionID() string
	NewRefreshTokenID() string
	CreateRefreshToken(ctx context.Context, token refreshToken) error
	CreateSession(ctx context.Context, s session) error
	MarkRefreshTokenUsed(ctx context.Context, tokenHash string, usedAt int64) (bool, error)
	MarkRefreshTokenReplaced(ctx context.Context, tokenHash, replacedBy string) error
	RevokeSession(ctx context.Context, sessionID string, revokedAt int64, reason string) error
	RevokeUserSession(ctx context.Context, userID, sessionID string, revokedAt int64, reason string) (bool, error)
	RevokeOtherUserSessions(ctx context.Context, userID, keepSessionID string, revokedAt int64, reason string) (int64, error)
	RevokeUserSessions(ctx context.Context, userID string, revokedAt int64, reason string) (int64, error)
	RevokeExcessUserSessions(ctx context.Context, userID string, keep int, revokedAt int64, reason string) (int64, error)
	UpdateSessionLastActiveAt(ctx context.Context, sessionID string, lastActiveAt int64) error
	ListActiveSessions(ctx context.Context, userID string, now int64, skip, limit int) ([]session, int64, error)
	ListPreviousSessions(ctx context.Context, userID string, now int64, limit int) ([]session, error)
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
	s3    *database.S3
}

func NewRepository(redis *database.Redis, mongo *database.Mongo, s3 *database.S3) Repository {
	return &repository{redis: redis, mongo: mongo, s3: s3}
}

// GetUserByEmail returns a nil user when no account uses the email address.
func (r *repository) GetUserByEmail(ctx context.Context, email string) (*user, error) {
	var doc userDocument

	err := r.mongo.Collection(database.UsersCollection).FindOne(ctx, bson.M{"email": email}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: get user by email: %w", err)
	}

	return &user{
		ID:             doc.ID.Hex(),
		FirstName:      doc.FirstName,
		LastName:       doc.LastName,
		Email:          doc.Email,
		Username:       doc.Username,
		ProfilePhotoID: doc.ProfilePhotoID,
		PasswordHash:   doc.PasswordHash,
		CreatedAt:      doc.CreatedAt,
		UpdatedAt:      doc.UpdatedAt,
	}, nil
}

// GetUserByID returns a nil user when no account has the id.
func (r *repository) GetUserByID(ctx context.Context, id string) (*user, error) {
	objectID, err := objectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var doc userDocument

	err = r.mongo.Collection(database.UsersCollection).FindOne(ctx, bson.M{"_id": objectID}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: get user by id: %w", err)
	}

	return &user{
		ID:             doc.ID.Hex(),
		FirstName:      doc.FirstName,
		LastName:       doc.LastName,
		Email:          doc.Email,
		Username:       doc.Username,
		ProfilePhotoID: doc.ProfilePhotoID,
		PasswordHash:   doc.PasswordHash,
		CreatedAt:      doc.CreatedAt,
		UpdatedAt:      doc.UpdatedAt,
	}, nil
}

func (r *repository) UsernameExists(ctx context.Context, username string) (bool, error) {
	count, err := r.mongo.Collection(database.UsersCollection).CountDocuments(ctx, bson.M{"username": username})
	if err != nil {
		return false, fmt.Errorf("auth: check username existence: %w", err)
	}

	return count > 0, nil
}

var errDuplicateUser = errors.New("auth: duplicate user")

// CreateUser inserts a new user and returns errDuplicateUser when a unique index rejects the write.
func (r *repository) CreateUser(ctx context.Context, u user) error {
	doc := userDocument{
		ID:             bson.NewObjectID(),
		FirstName:      u.FirstName,
		LastName:       u.LastName,
		Email:          u.Email,
		Username:       u.Username,
		ProfilePhotoID: database.FallbackProfilePhotoObjectName,
		PasswordHash:   u.PasswordHash,
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
	}

	if _, err := r.mongo.Collection(database.UsersCollection).InsertOne(ctx, doc); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return errDuplicateUser
		}

		return fmt.Errorf("auth: create user: %w", err)
	}

	return nil
}

// GetMFAByUserID returns the user's MFA device, or nil when the user has none.
func (r *repository) GetMFAByUserID(ctx context.Context, userID string) (*mfa, error) {
	id, err := objectIDFromHex(userID)
	if err != nil {
		return nil, err
	}

	var doc mfaDocument

	err = r.mongo.Collection(database.MFACollection).FindOne(ctx, bson.M{"user_id": id}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: get mfa by user id: %w", err)
	}

	record := &mfa{
		DeviceName:      doc.DeviceName,
		EncryptedSecret: doc.EncryptedSecret,
		CreatedAt:       doc.CreatedAt,
	}
	if doc.VerifiedAt != nil {
		record.VerifiedAt = *doc.VerifiedAt
	}

	return record, nil
}

// StoreMFADevice creates the user's MFA record or replaces the unverified one.
func (r *repository) StoreMFADevice(ctx context.Context, userID string, device mfa) error {
	id, err := objectIDFromHex(userID)
	if err != nil {
		return err
	}

	_, err = r.mongo.Collection(database.MFACollection).UpdateOne(
		ctx,
		bson.M{"user_id": id},
		bson.M{
			"$set": bson.M{
				"device_name":      device.DeviceName,
				"encrypted_secret": device.EncryptedSecret,
				"created_at":       device.CreatedAt,
				"verified_at":      0,
				"recovery_codes":   bson.A{},
			},
			"$setOnInsert": bson.M{"_id": bson.NewObjectID()},
		},
		options.UpdateOne().SetUpsert(true),
	)
	if err != nil {
		return fmt.Errorf("auth: store mfa device: %w", err)
	}

	return nil
}

// MarkMFAVerified sets verified_at and the recovery codes only while MFA is still unverified. It returns false when it was already verified.
func (r *repository) MarkMFAVerified(ctx context.Context, userID string, verifiedAt int64, recoveryCodeHashes []string) (bool, error) {
	id, err := objectIDFromHex(userID)
	if err != nil {
		return false, err
	}

	// A code is spent only by deleting the document, so nothing is marked per code.
	codes := make(bson.A, 0, len(recoveryCodeHashes))
	for _, hash := range recoveryCodeHashes {
		codes = append(codes, hash)
	}

	err = r.mongo.Collection(database.MFACollection).FindOneAndUpdate(
		ctx,
		bson.M{"user_id": id, "verified_at": 0},
		bson.M{"$set": bson.M{"verified_at": verifiedAt, "recovery_codes": codes}},
	).Err()
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("auth: mark mfa verified: %w", err)
	}

	return true, nil
}

// DeleteMFA removes the user's MFA record only while it is verified. It returns false when there was none to delete.
func (r *repository) DeleteMFA(ctx context.Context, userID string) (bool, error) {
	id, err := objectIDFromHex(userID)
	if err != nil {
		return false, err
	}

	result, err := r.mongo.Collection(database.MFACollection).DeleteOne(ctx, bson.M{"user_id": id, "verified_at": bson.M{"$gt": 0}})
	if err != nil {
		return false, fmt.Errorf("auth: delete mfa: %w", err)
	}

	return result.DeletedCount > 0, nil
}

// DeleteMFAByRecoveryCode removes the user's verified MFA record only when it holds the hash of the recovery code. It returns false when the code is not one of the record's codes.
func (r *repository) DeleteMFAByRecoveryCode(ctx context.Context, userID, recoveryCodeHash string) (bool, error) {
	id, err := objectIDFromHex(userID)
	if err != nil {
		return false, err
	}

	result, err := r.mongo.Collection(database.MFACollection).DeleteOne(ctx, bson.M{
		"user_id":        id,
		"verified_at":    bson.M{"$gt": 0},
		"recovery_codes": recoveryCodeHash,
	})
	if err != nil {
		return false, fmt.Errorf("auth: delete mfa by recovery code: %w", err)
	}

	return result.DeletedCount > 0, nil
}

// GetRefreshTokenByHash returns a nil record when no token has the hash.
func (r *repository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*refreshToken, error) {
	var doc refreshTokenDocument

	err := r.mongo.Collection(database.RefreshTokensCollection).FindOne(ctx, bson.M{"token_hash": tokenHash}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: get refresh token by hash: %w", err)
	}

	return &refreshToken{
		ID:        doc.ID.Hex(),
		SessionID: doc.SessionID.Hex(),
		TokenHash: doc.TokenHash,
		CreatedAt: doc.CreatedAt,
		ExpiresAt: doc.ExpiresAt,
		UsedAt:    doc.UsedAt,
	}, nil
}

// GetSessionByID returns a nil session when the id is unknown.
func (r *repository) GetSessionByID(ctx context.Context, sessionID string) (*session, error) {
	id, err := objectIDFromHex(sessionID)
	if err != nil {
		return nil, err
	}

	var doc sessionDocument

	err = r.mongo.Collection(database.SessionsCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: get session by id: %w", err)
	}

	return &session{
		ID:            doc.ID.Hex(),
		UserID:        doc.UserID.Hex(),
		UserAgent:     doc.UserAgent,
		IP:            doc.IP,
		Geolocation:   doc.Geolocation,
		AbsExpiry:     doc.AbsExpiry,
		CreatedAt:     doc.CreatedAt,
		LastActiveAt:  doc.LastActiveAt,
		RevokedAt:     doc.RevokedAt,
		RevokedReason: doc.RevokedReason,
	}, nil
}

func (r *repository) NewSessionID() string {
	return bson.NewObjectID().Hex()
}

func (r *repository) NewRefreshTokenID() string {
	return bson.NewObjectID().Hex()
}

func (r *repository) CreateRefreshToken(ctx context.Context, token refreshToken) error {
	id, err := objectIDFromHex(token.ID)
	if err != nil {
		return err
	}

	sessionID, err := objectIDFromHex(token.SessionID)
	if err != nil {
		return err
	}

	doc := refreshTokenDocument{
		ID:        id,
		SessionID: sessionID,
		TokenHash: token.TokenHash,
		CreatedAt: token.CreatedAt,
		ExpiresAt: token.ExpiresAt,
	}

	if _, err := r.mongo.Collection(database.RefreshTokensCollection).InsertOne(ctx, doc); err != nil {
		return fmt.Errorf("auth: create refresh token: %w", err)
	}

	return nil
}

func (r *repository) CreateSession(ctx context.Context, s session) error {
	id, err := objectIDFromHex(s.ID)
	if err != nil {
		return err
	}

	userID, err := objectIDFromHex(s.UserID)
	if err != nil {
		return err
	}

	doc := sessionDocument{
		ID:           id,
		UserID:       userID,
		UserAgent:    s.UserAgent,
		IP:           s.IP,
		Geolocation:  s.Geolocation,
		AbsExpiry:    s.AbsExpiry,
		CreatedAt:    s.CreatedAt,
		LastActiveAt: s.LastActiveAt,
	}

	if _, err := r.mongo.Collection(database.SessionsCollection).InsertOne(ctx, doc); err != nil {
		return fmt.Errorf("auth: create session: %w", err)
	}

	return nil
}

// MarkRefreshTokenUsed sets used_at only while the token is still unused. It returns false when the token was already used.
func (r *repository) MarkRefreshTokenUsed(ctx context.Context, tokenHash string, usedAt int64) (bool, error) {
	err := r.mongo.Collection(database.RefreshTokensCollection).FindOneAndUpdate(
		ctx,
		bson.M{"token_hash": tokenHash, "used_at": nil},
		bson.M{"$set": bson.M{"used_at": usedAt}},
	).Err()
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("auth: mark refresh token used: %w", err)
	}

	return true, nil
}

func (r *repository) MarkRefreshTokenReplaced(ctx context.Context, tokenHash, replacedBy string) error {
	replacedByID, err := objectIDFromHex(replacedBy)
	if err != nil {
		return err
	}

	_, err = r.mongo.Collection(database.RefreshTokensCollection).UpdateOne(
		ctx,
		bson.M{"token_hash": tokenHash},
		bson.M{"$set": bson.M{"replaced_by": replacedByID}},
	)
	if err != nil {
		return fmt.Errorf("auth: mark refresh token replaced: %w", err)
	}

	return nil
}

// RevokeSession keeps the reason of an earlier revocation and blocks the access tokens of the session.
func (r *repository) RevokeSession(ctx context.Context, sessionID string, revokedAt int64, reason string) error {
	id, err := objectIDFromHex(sessionID)
	if err != nil {
		return err
	}

	_, err = r.mongo.Collection(database.SessionsCollection).UpdateOne(
		ctx,
		bson.M{"_id": id, "revoked_at": nil},
		bson.M{"$set": bson.M{"revoked_at": revokedAt, "revoked_reason": reason}},
	)
	if err != nil {
		return fmt.Errorf("auth: revoke session: %w", err)
	}

	return r.blockSessions(ctx, sessionID)
}

// RevokeUserSession revokes the session only while it is alive and belongs to the user. It returns false when no such session was left.
func (r *repository) RevokeUserSession(ctx context.Context, userID, sessionID string, revokedAt int64, reason string) (bool, error) {
	userObjectID, err := objectIDFromHex(userID)
	if err != nil {
		return false, err
	}

	sessionObjectID, err := objectIDFromHex(sessionID)
	if err != nil {
		return false, err
	}

	result, err := r.mongo.Collection(database.SessionsCollection).UpdateOne(
		ctx,
		bson.M{"_id": sessionObjectID, "user_id": userObjectID, "revoked_at": nil},
		bson.M{"$set": bson.M{"revoked_at": revokedAt, "revoked_reason": reason}},
	)
	if err != nil {
		return false, fmt.Errorf("auth: revoke user session: %w", err)
	}
	if result.MatchedCount == 0 {
		return false, nil
	}

	return true, r.blockSessions(ctx, sessionID)
}

// RevokeOtherUserSessions revokes every live session of the user except keepSessionID. It returns how many were revoked.
func (r *repository) RevokeOtherUserSessions(ctx context.Context, userID, keepSessionID string, revokedAt int64, reason string) (int64, error) {
	userObjectID, err := objectIDFromHex(userID)
	if err != nil {
		return 0, err
	}

	keepObjectID, err := objectIDFromHex(keepSessionID)
	if err != nil {
		return 0, err
	}

	return r.revokeSessions(ctx, bson.M{"user_id": userObjectID, "_id": bson.M{"$ne": keepObjectID}, "revoked_at": nil}, revokedAt, reason)
}

// RevokeUserSessions revokes every live session of the user. It returns how many were revoked.
func (r *repository) RevokeUserSessions(ctx context.Context, userID string, revokedAt int64, reason string) (int64, error) {
	userObjectID, err := objectIDFromHex(userID)
	if err != nil {
		return 0, err
	}

	return r.revokeSessions(ctx, bson.M{"user_id": userObjectID, "revoked_at": nil}, revokedAt, reason)
}

// RevokeExcessUserSessions revokes the least recently used live sessions of the user beyond the newest keep. It returns how many were revoked.
func (r *repository) RevokeExcessUserSessions(ctx context.Context, userID string, keep int, revokedAt int64, reason string) (int64, error) {
	userObjectID, err := objectIDFromHex(userID)
	if err != nil {
		return 0, err
	}

	collection := r.mongo.Collection(database.SessionsCollection)

	cursor, err := collection.Find(ctx, bson.M{"user_id": userObjectID, "revoked_at": nil, "abs_expiry": bson.M{"$gt": revokedAt}}, options.Find().
		SetSort(bson.D{{Key: "last_active_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetSkip(int64(keep)).
		SetProjection(bson.M{"_id": 1}))
	if err != nil {
		return 0, fmt.Errorf("auth: find excess sessions: %w", err)
	}

	var docs []struct {
		ID bson.ObjectID `bson:"_id"`
	}
	if err := cursor.All(ctx, &docs); err != nil {
		return 0, fmt.Errorf("auth: read excess sessions: %w", err)
	}
	if len(docs) == 0 {
		return 0, nil
	}

	ids := make(bson.A, 0, len(docs))
	sessionIDs := make([]string, 0, len(docs))
	for _, doc := range docs {
		ids = append(ids, doc.ID)
		sessionIDs = append(sessionIDs, doc.ID.Hex())
	}

	result, err := collection.UpdateMany(ctx, bson.M{"_id": bson.M{"$in": ids}, "revoked_at": nil}, bson.M{"$set": bson.M{"revoked_at": revokedAt, "revoked_reason": reason}})
	if err != nil {
		return 0, fmt.Errorf("auth: revoke excess sessions: %w", err)
	}

	return result.ModifiedCount, r.blockSessions(ctx, sessionIDs...)
}

// revokeSessions revokes every session matching filter and returns how many this call revoked.
func (r *repository) revokeSessions(ctx context.Context, filter bson.M, revokedAt int64, reason string) (int64, error) {
	collection := r.mongo.Collection(database.SessionsCollection)

	// The ids are read first: the update below does not report which sessions it revoked.
	cursor, err := collection.Find(ctx, filter, options.Find().SetProjection(bson.M{"_id": 1}))
	if err != nil {
		return 0, fmt.Errorf("auth: find live sessions: %w", err)
	}

	var docs []struct {
		ID bson.ObjectID `bson:"_id"`
	}
	if err := cursor.All(ctx, &docs); err != nil {
		return 0, fmt.Errorf("auth: read live sessions: %w", err)
	}
	if len(docs) == 0 {
		return 0, nil
	}

	result, err := collection.UpdateMany(ctx, filter, bson.M{"$set": bson.M{"revoked_at": revokedAt, "revoked_reason": reason}})
	if err != nil {
		return 0, fmt.Errorf("auth: revoke sessions: %w", err)
	}
	if result.ModifiedCount == 0 {
		return 0, nil
	}

	sessionIDs := make([]string, 0, len(docs))
	for _, doc := range docs {
		sessionIDs = append(sessionIDs, doc.ID.Hex())
	}
	if err := r.blockSessions(ctx, sessionIDs...); err != nil {
		return 0, err
	}

	return result.ModifiedCount, nil
}

// blockSessions adds the session ids to Redis in one atomic step. AuthGuard rejects the access tokens of a blocked session at once; the keys expire when those tokens would have expired anyway.
func (r *repository) blockSessions(ctx context.Context, sessionIDs ...string) error {
	if len(sessionIDs) == 0 {
		return nil
	}

	pipe := r.redis.Client().TxPipeline()
	for _, sessionID := range sessionIDs {
		pipe.Set(ctx, middleware.RevokedSessionKey(sessionID), 1, accessTokenExpiry)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("auth: block revoked sessions: %w", err)
	}

	return nil
}

func (r *repository) UpdateSessionLastActiveAt(ctx context.Context, sessionID string, lastActiveAt int64) error {
	id, err := objectIDFromHex(sessionID)
	if err != nil {
		return err
	}

	_, err = r.mongo.Collection(database.SessionsCollection).UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"last_active_at": lastActiveAt}},
	)
	if err != nil {
		return fmt.Errorf("auth: update session last active at: %w", err)
	}

	return nil
}

// ListActiveSessions returns one page of the user's sessions that are neither revoked nor past their absolute expiry, most recently used first. It also returns how many such sessions exist.
func (r *repository) ListActiveSessions(ctx context.Context, userID string, now int64, skip, limit int) ([]session, int64, error) {
	userObjectID, err := objectIDFromHex(userID)
	if err != nil {
		return nil, 0, err
	}

	filter := bson.M{"user_id": userObjectID, "revoked_at": nil, "abs_expiry": bson.M{"$gt": now}}

	total, err := r.mongo.Collection(database.SessionsCollection).CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("auth: count active sessions: %w", err)
	}

	sessions, err := r.findSessions(ctx, filter, skip, limit)
	if err != nil {
		return nil, 0, err
	}

	return sessions, total, nil
}

// ListPreviousSessions returns the newest limit sessions of the user that are revoked or past their absolute expiry, most recently used first.
func (r *repository) ListPreviousSessions(ctx context.Context, userID string, now int64, limit int) ([]session, error) {
	userObjectID, err := objectIDFromHex(userID)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"user_id": userObjectID,
		"$or": bson.A{
			bson.M{"revoked_at": bson.M{"$ne": nil}},
			bson.M{"abs_expiry": bson.M{"$lte": now}},
		},
	}

	return r.findSessions(ctx, filter, 0, limit)
}

// findSessions reads the given page of the sessions matching filter, most recently used first. Sessions last used in the same millisecond are ordered by their id.
func (r *repository) findSessions(ctx context.Context, filter bson.M, skip, limit int) ([]session, error) {
	cursor, err := r.mongo.Collection(database.SessionsCollection).Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "last_active_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetSkip(int64(skip)).
		SetLimit(int64(limit)))
	if err != nil {
		return nil, fmt.Errorf("auth: find sessions: %w", err)
	}

	var docs []sessionDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("auth: read sessions: %w", err)
	}

	sessions := make([]session, 0, len(docs))
	for _, doc := range docs {
		sessions = append(sessions, session{
			ID:            doc.ID.Hex(),
			UserID:        doc.UserID.Hex(),
			UserAgent:     doc.UserAgent,
			IP:            doc.IP,
			Geolocation:   doc.Geolocation,
			AbsExpiry:     doc.AbsExpiry,
			CreatedAt:     doc.CreatedAt,
			LastActiveAt:  doc.LastActiveAt,
			RevokedAt:     doc.RevokedAt,
			RevokedReason: doc.RevokedReason,
		})
	}

	return sessions, nil
}

// UpdateUserPassword returns ErrUserNotFound when no account uses the email address.
func (r *repository) UpdateUserPassword(ctx context.Context, email, passwordHash string, updatedAt int64) error {
	result, err := r.mongo.Collection(database.UsersCollection).UpdateOne(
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

func objectIDFromHex(hex string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		return bson.ObjectID{}, fmt.Errorf("auth: parse object id: %w", err)
	}

	return id, nil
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
