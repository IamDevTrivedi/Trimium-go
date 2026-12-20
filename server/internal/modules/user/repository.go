package user

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/image/webp"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
)

type user struct {
	ID             string
	FirstName      string
	LastName       string
	Email          string
	Username       string
	ProfilePhotoID string
	CreatedAt      int64
	UpdatedAt      int64
}

type upload struct {
	ID          string
	UserID      string
	ContentType string
	Status      string
	CreatedAt   int64
	UpdatedAt   int64
}

type profilePhotoUploadObject struct {
	Size   int64
	Width  int
	Height int
}

// The MongoDB form of the records above. Only the repository works with these.
type userDocument struct {
	ID             bson.ObjectID `bson:"_id"`
	FirstName      string        `bson:"first_name"`
	LastName       string        `bson:"last_name"`
	Email          string        `bson:"email"`
	Username       string        `bson:"username"`
	ProfilePhotoID string        `bson:"profile_photo_id"`
	CreatedAt      int64         `bson:"created_at"`
	UpdatedAt      int64         `bson:"updated_at"`
}

type uploadDocument struct {
	ID          bson.ObjectID `bson:"_id"`
	UserID      bson.ObjectID `bson:"user_id"`
	ContentType string        `bson:"content_type"`
	Status      string        `bson:"status"`
	CreatedAt   int64         `bson:"created_at"`
	UpdatedAt   int64         `bson:"updated_at"`
}

type Repository interface {
	GetUserByID(ctx context.Context, id string) (*user, error)
	UsernameTakenBy(ctx context.Context, username, exceptUserID string) (bool, error)
	UpdateProfile(ctx context.Context, id, firstName, lastName, username string, updatedAt int64) error
	ProfilePhotoURL(profilePhotoID string) string
	NewUploadID() string
	CreateUpload(ctx context.Context, u upload) error
	CreateProfilePhotoUploadURL(ctx context.Context, uploadID, contentType string) (string, error)
	GetUploadByID(ctx context.Context, id string) (*upload, error)
	GetProfilePhotoUploadObject(ctx context.Context, uploadID, contentType string) (*profilePhotoUploadObject, error)
	MoveProfilePhotoToPublic(ctx context.Context, uploadID string) error
	UpdateUploadStatus(ctx context.Context, id, fromStatus, toStatus string, updatedAt int64) error
	UpdateProfilePhotoID(ctx context.Context, userID, profilePhotoID string, updatedAt int64) error
}

type repository struct {
	redis *database.Redis
	mongo *database.Mongo
	s3    *database.S3
}

func NewRepository(redis *database.Redis, mongo *database.Mongo, s3 *database.S3) Repository {
	return &repository{redis: redis, mongo: mongo, s3: s3}
}

var profilePhotoImageDecoders = map[string]func(io.Reader) (image.Config, error){
	"image/webp": webp.DecodeConfig,
	"image/jpeg": jpeg.DecodeConfig,
	"image/png":  png.DecodeConfig,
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
		ID:             doc.ID.Hex(),
		FirstName:      doc.FirstName,
		LastName:       doc.LastName,
		Email:          doc.Email,
		Username:       doc.Username,
		ProfilePhotoID: doc.ProfilePhotoID,
		CreatedAt:      doc.CreatedAt,
		UpdatedAt:      doc.UpdatedAt,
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

// ProfilePhotoURL is the URL that reads the profile photo of an account.
func (r *repository) ProfilePhotoURL(profilePhotoID string) string {
	return r.s3.PublicProfilePhotoURL(profilePhotoID)
}

func (r *repository) NewUploadID() string {
	return bson.NewObjectID().Hex()
}

func (r *repository) CreateUpload(ctx context.Context, u upload) error {
	id, err := bson.ObjectIDFromHex(u.ID)
	if err != nil {
		return fmt.Errorf("user: parse object id: %w", err)
	}

	userID, err := bson.ObjectIDFromHex(u.UserID)
	if err != nil {
		return fmt.Errorf("user: parse object id: %w", err)
	}

	doc := uploadDocument{
		ID:          id,
		UserID:      userID,
		ContentType: u.ContentType,
		Status:      u.Status,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}

	if _, err := r.mongo.Collection(database.UploadsCollection).InsertOne(ctx, doc); err != nil {
		return fmt.Errorf("user: create upload: %w", err)
	}

	return nil
}

// CreateProfilePhotoUploadURL returns a presigned PUT URL. The upload must send the given content type.
func (r *repository) CreateProfilePhotoUploadURL(ctx context.Context, uploadID, contentType string) (string, error) {
	signed, err := r.s3.PresignClient().PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(r.s3.Bucket()),
		Key:         aws.String(r.s3.ProfilePhotoUploadKey(uploadID)),
		ContentType: aws.String(contentType),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = r.s3.PresignExpires()
	})
	if err != nil {
		return "", fmt.Errorf("user: presign profile photo upload: %w", err)
	}

	return signed.URL, nil
}

// GetUploadByID returns a nil upload when no upload has the id.
func (r *repository) GetUploadByID(ctx context.Context, id string) (*upload, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("user: parse object id: %w", err)
	}

	var doc uploadDocument

	err = r.mongo.Collection(database.UploadsCollection).FindOne(ctx, bson.M{"_id": objectID}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("user: get upload by id: %w", err)
	}

	return &upload{
		ID:          doc.ID.Hex(),
		UserID:      doc.UserID.Hex(),
		ContentType: doc.ContentType,
		Status:      doc.Status,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}, nil
}

// GetProfilePhotoUploadObject describes an uploaded file. It returns nil when the object is missing, and a Width and Height of 0 when the bytes are not an image of the content type.
func (r *repository) GetProfilePhotoUploadObject(ctx context.Context, uploadID, contentType string) (*profilePhotoUploadObject, error) {
	bucket := aws.String(r.s3.Bucket())
	key := aws.String(r.s3.ProfilePhotoUploadKey(uploadID))

	head, err := r.s3.Client().HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: bucket,
		Key:    key,
	})
	if database.IsS3NotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("user: head profile photo upload: %w", err)
	}

	object := &profilePhotoUploadObject{Size: aws.ToInt64(head.ContentLength)}

	get, err := r.s3.Client().GetObject(ctx, &s3.GetObjectInput{
		Bucket: bucket,
		Key:    key,
	})
	if err != nil {
		return nil, fmt.Errorf("user: get profile photo upload: %w", err)
	}
	defer get.Body.Close()

	if decode := profilePhotoImageDecoders[contentType]; decode != nil {
		config, err := decode(get.Body)
		if err == nil {
			object.Width = config.Width
			object.Height = config.Height
		}
	}

	return object, nil
}

// MoveProfilePhotoToPublic copies the uploaded object under the public prefix and deletes the source.
func (r *repository) MoveProfilePhotoToPublic(ctx context.Context, uploadID string) error {
	bucket := aws.String(r.s3.Bucket())

	_, err := r.s3.Client().CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     bucket,
		Key:        aws.String(r.s3.PublicProfilePhotoKey(uploadID)),
		CopySource: aws.String(r.s3.ProfilePhotoUploadCopySource(uploadID)),
	})
	if err != nil {
		return fmt.Errorf("user: copy profile photo upload: %w", err)
	}

	_, err = r.s3.Client().DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: bucket,
		Key:    aws.String(r.s3.ProfilePhotoUploadKey(uploadID)),
	})
	if err != nil {
		return fmt.Errorf("user: delete profile photo upload: %w", err)
	}

	return nil
}

// UpdateUploadStatus moves an upload from fromStatus to toStatus. An upload that is not in fromStatus is left as it is.
func (r *repository) UpdateUploadStatus(ctx context.Context, id, fromStatus, toStatus string, updatedAt int64) error {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("user: parse object id: %w", err)
	}

	_, err = r.mongo.Collection(database.UploadsCollection).UpdateOne(
		ctx,
		bson.M{"_id": objectID, "status": fromStatus},
		bson.M{"$set": bson.M{
			"status":     toStatus,
			"updated_at": updatedAt,
		}},
	)
	if err != nil {
		return fmt.Errorf("user: update upload status: %w", err)
	}

	return nil
}

// UpdateProfilePhotoID sets the profile photo of an account.
func (r *repository) UpdateProfilePhotoID(ctx context.Context, userID, profilePhotoID string, updatedAt int64) error {
	objectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("user: parse object id: %w", err)
	}

	_, err = r.mongo.Collection(database.UsersCollection).UpdateOne(
		ctx,
		bson.M{"_id": objectID},
		bson.M{"$set": bson.M{
			"profile_photo_id": profilePhotoID,
			"updated_at":       updatedAt,
		}},
	)
	if err != nil {
		return fmt.Errorf("user: update profile photo: %w", err)
	}

	return nil
}
