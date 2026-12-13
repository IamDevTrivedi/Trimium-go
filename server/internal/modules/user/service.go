package user

import (
	"context"
	"errors"
	"fmt"
	"time"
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

type ProfileResponse struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

var ErrUserNotFound = errors.New("user: user not found")
var ErrUsernameTaken = errors.New("user: username is already taken")

type Service interface {
	GetProfile(ctx context.Context, input GetProfileInput) (*ProfileResponse, error)
	UpdateProfile(ctx context.Context, input UpdateProfileInput) (*ProfileResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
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
		ID:        existing.ID,
		FirstName: existing.FirstName,
		LastName:  existing.LastName,
		Email:     existing.Email,
		Username:  existing.Username,
		CreatedAt: existing.CreatedAt,
		UpdatedAt: existing.UpdatedAt,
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
		ID:        existing.ID,
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Email:     existing.Email,
		Username:  input.Username,
		CreatedAt: existing.CreatedAt,
		UpdatedAt: updatedAt,
	}, nil
}
