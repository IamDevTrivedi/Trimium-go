package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/queue"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/validation"
)

type GetProfileInput struct {
	UserID string
}

type UpdateProfileInput struct {
	UserID    string
	FirstName string
	LastName  string
	Username  string
}

type CreateProfilePhotoUploadURLInput struct {
	UserID      string
	ContentType string
}

type ConfirmProfilePhotoInput struct {
	UserID   string
	UploadID string
}

type ProfileResponse struct {
	ID              string `json:"id"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Email           string `json:"email"`
	Username        string `json:"username"`
	ProfilePhotoID  string `json:"profile_photo_id"`
	ProfilePhotoURL string `json:"profile_photo_url"`
	CreatedAt       int64  `json:"created_at"`
	UpdatedAt       int64  `json:"updated_at"`
}

type ProfilePhotoUploadURLResponse struct {
	URL      string `json:"url"`
	UploadID string `json:"upload_id"`
}

var ErrUserNotFound = errors.New("user: user not found")
var ErrUsernameTaken = errors.New("user: username is already taken")
var ErrUploadNotFound = errors.New("user: upload not found")
var ErrUploadNotPending = errors.New("user: upload is not pending")
var ErrInvalidProfilePhotoSize = errors.New("user: invalid profile photo size")
var ErrInvalidProfilePhotoImage = errors.New("user: invalid profile photo image")
var ErrInvalidProfilePhotoDimensions = errors.New("user: invalid profile photo dimensions")

type Service interface {
	GetProfile(ctx context.Context, input GetProfileInput) (*ProfileResponse, error)
	UpdateProfile(ctx context.Context, input UpdateProfileInput) (*ProfileResponse, error)
	CreateProfilePhotoUploadURL(ctx context.Context, input CreateProfilePhotoUploadURLInput) (*ProfilePhotoUploadURLResponse, error)
	ConfirmProfilePhoto(ctx context.Context, input ConfirmProfilePhotoInput) (*ProfileResponse, error)
}

type service struct {
	repo  Repository
	queue queue.Queue
}

func NewService(repo Repository, queue queue.Queue) Service {
	return &service{
		repo:  repo,
		queue: queue,
	}
}

func (s *service) GetProfile(ctx context.Context, input GetProfileInput) (*ProfileResponse, error) {
	existing, err := s.repo.GetUserByID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("user: get user by id: %w", err)
	}
	if existing == nil {
		return nil, ErrUserNotFound
	}

	return &ProfileResponse{
		ID:              existing.ID,
		FirstName:       existing.FirstName,
		LastName:        existing.LastName,
		Email:           existing.Email,
		Username:        existing.Username,
		ProfilePhotoID:  existing.ProfilePhotoID,
		ProfilePhotoURL: s.repo.ProfilePhotoURL(existing.ProfilePhotoID),
		CreatedAt:       existing.CreatedAt,
		UpdatedAt:       existing.UpdatedAt,
	}, nil
}

func (s *service) UpdateProfile(ctx context.Context, input UpdateProfileInput) (*ProfileResponse, error) {
	existing, err := s.repo.GetUserByID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("user: get user by id: %w", err)
	}
	if existing == nil {
		return nil, ErrUserNotFound
	}

	// An unchanged username is the account's own, so it cannot be taken.
	if input.Username != existing.Username {
		taken, err := s.repo.UsernameTakenBy(ctx, input.Username, existing.ID)
		if err != nil {
			return nil, fmt.Errorf("user: check username: %w", err)
		}
		if taken {
			return nil, ErrUsernameTaken
		}
	}

	updatedAt := time.Now().UnixMilli()
	if err := s.repo.UpdateProfile(ctx, existing.ID, input.FirstName, input.LastName, input.Username, updatedAt); err != nil {
		return nil, err
	}

	return &ProfileResponse{
		ID:              existing.ID,
		FirstName:       input.FirstName,
		LastName:        input.LastName,
		Email:           existing.Email,
		Username:        input.Username,
		ProfilePhotoID:  existing.ProfilePhotoID,
		ProfilePhotoURL: s.repo.ProfilePhotoURL(existing.ProfilePhotoID),
		CreatedAt:       existing.CreatedAt,
		UpdatedAt:       updatedAt,
	}, nil
}

func (s *service) CreateProfilePhotoUploadURL(ctx context.Context, input CreateProfilePhotoUploadURLInput) (*ProfilePhotoUploadURLResponse, error) {
	existing, err := s.repo.GetUserByID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("user: get user by id: %w", err)
	}
	if existing == nil {
		return nil, ErrUserNotFound
	}

	uploadID := s.repo.NewUploadID()
	now := time.Now().UnixMilli()
	if err := s.repo.CreateUpload(ctx, upload{
		ID:          uploadID,
		UserID:      existing.ID,
		ContentType: input.ContentType,
		Status:      uploadStatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		return nil, err
	}

	url, err := s.repo.CreateProfilePhotoUploadURL(ctx, uploadID, input.ContentType)
	if err != nil {
		return nil, err
	}

	return &ProfilePhotoUploadURLResponse{URL: url, UploadID: uploadID}, nil
}

func (s *service) ConfirmProfilePhoto(ctx context.Context, input ConfirmProfilePhotoInput) (*ProfileResponse, error) {
	existing, err := s.repo.GetUserByID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("user: get user by id: %w", err)
	}
	if existing == nil {
		return nil, ErrUserNotFound
	}

	upload, err := s.repo.GetUploadByID(ctx, input.UploadID)
	if err != nil {
		return nil, fmt.Errorf("user: get upload by id: %w", err)
	}
	if upload == nil || upload.UserID != existing.ID {
		return nil, ErrUploadNotFound
	}

	if upload.Status == uploadStatusProcessed {
		return s.applyProfilePhoto(ctx, existing, upload.ID)
	}
	if upload.Status != uploadStatusPending {
		return nil, ErrUploadNotPending
	}

	object, err := s.repo.GetProfilePhotoUploadObject(ctx, upload.ID, upload.ContentType)
	if err != nil {
		return nil, fmt.Errorf("user: get profile photo upload object: %w", err)
	}
	if object == nil {
		return nil, ErrUploadNotFound
	}

	var ruleErr error
	switch {
	case !validation.IsValidProfilePhotoSize(object.Size):
		ruleErr = ErrInvalidProfilePhotoSize
	case !validation.IsValidProfilePhotoImage(object.Width, object.Height):
		ruleErr = ErrInvalidProfilePhotoImage
	case !validation.IsValidProfilePhotoDimensions(object.Width, object.Height):
		ruleErr = ErrInvalidProfilePhotoDimensions
	}
	if ruleErr != nil {
		if err := s.repo.UpdateUploadStatus(ctx, upload.ID, uploadStatusPending, uploadStatusFailed, time.Now().UnixMilli()); err != nil {
			return nil, err
		}
		return nil, ruleErr
	}

	if err := s.repo.MoveProfilePhotoToPublic(ctx, upload.ID); err != nil {
		return nil, err
	}

	if err := s.repo.UpdateUploadStatus(ctx, upload.ID, uploadStatusPending, uploadStatusProcessed, time.Now().UnixMilli()); err != nil {
		return nil, err
	}

	return s.applyProfilePhoto(ctx, existing, upload.ID)
}

// applyProfilePhoto points the account at an upload that is processed.
func (s *service) applyProfilePhoto(ctx context.Context, existing *user, uploadID string) (*ProfileResponse, error) {
	updatedAt := time.Now().UnixMilli()
	if err := s.repo.UpdateProfilePhotoID(ctx, existing.ID, uploadID, updatedAt); err != nil {
		return nil, err
	}

	return &ProfileResponse{
		ID:              existing.ID,
		FirstName:       existing.FirstName,
		LastName:        existing.LastName,
		Email:           existing.Email,
		Username:        existing.Username,
		ProfilePhotoID:  uploadID,
		ProfilePhotoURL: s.repo.ProfilePhotoURL(uploadID),
		CreatedAt:       existing.CreatedAt,
		UpdatedAt:       updatedAt,
	}, nil
}
